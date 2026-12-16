using System.Text.RegularExpressions;
using ChatRoomDotnet.Contracts;
using ChatRoomDotnet.Data;
using ChatRoomDotnet.Models;
using Microsoft.EntityFrameworkCore;

namespace ChatRoomDotnet.Services;

public class WorkspaceService(AppDbContext db)
{
    private static readonly Regex SlugPattern = new(
        "^[a-z0-9]+(?:-[a-z0-9]+)*$",
        RegexOptions.Compiled);

    public async Task<ServiceResult<WorkspaceResponse>> CreateAsync(
        string ownerId,
        CreateWorkspaceRequest request,
        CancellationToken cancellationToken = default)
    {
        var name = request.Name?.Trim();
        var slug = request.Slug?.Trim().ToLowerInvariant();

        if (string.IsNullOrWhiteSpace(name) || name.Length > 80)
        {
            return ServiceResult<WorkspaceResponse>.Failure(
                ServiceErrorKind.Validation,
                "Name is required and must be at most 80 characters.");
        }

        if (string.IsNullOrWhiteSpace(slug)
            || slug.Length is < 2 or > 48
            || !SlugPattern.IsMatch(slug))
        {
            return ServiceResult<WorkspaceResponse>.Failure(
                ServiceErrorKind.Validation,
                "Slug must be 2-48 characters of lowercase letters, digits, and single hyphens.");
        }

        if (await db.Workspaces.AnyAsync(w => w.Slug == slug, cancellationToken))
        {
            return ServiceResult<WorkspaceResponse>.Failure(
                ServiceErrorKind.Conflict,
                "A workspace with this slug already exists.");
        }

        var workspace = new Workspace
        {
            Name = name,
            Slug = slug,
            OwnerId = ownerId
        };

        db.Workspaces.Add(workspace);
        db.WorkspaceMembers.Add(new WorkspaceMember
        {
            WorkspaceId = workspace.Id,
            UserId = ownerId,
            Role = WorkspaceRole.Owner
        });

        try
        {
            // Both rows are inserted in one SaveChanges call, so they commit atomically.
            await db.SaveChangesAsync(cancellationToken);
        }
        catch (DbUpdateException)
        {
            // The pre-check can race with another request. Re-check to distinguish a slug
            // collision from an unrelated database failure.
            db.ChangeTracker.Clear();
            if (await db.Workspaces.AnyAsync(w => w.Slug == slug, cancellationToken))
            {
                return ServiceResult<WorkspaceResponse>.Failure(
                    ServiceErrorKind.Conflict,
                    "A workspace with this slug already exists.");
            }

            throw;
        }

        var response = new WorkspaceResponse(
            workspace.Id,
            workspace.Name,
            workspace.Slug,
            workspace.OwnerId,
            WorkspaceRole.Owner,
            workspace.CreatedAt);

        return ServiceResult<WorkspaceResponse>.Success(response);
    }

    public async Task<IReadOnlyList<WorkspaceResponse>> ListAsync(
        string userId,
        CancellationToken cancellationToken = default)
    {
        return await db.WorkspaceMembers
            .AsNoTracking()
            .Where(m => m.UserId == userId)
            .OrderByDescending(m => m.Workspace.CreatedAt)
            .Select(m => new WorkspaceResponse(
                m.Workspace.Id,
                m.Workspace.Name,
                m.Workspace.Slug,
                m.Workspace.OwnerId,
                m.Role,
                m.Workspace.CreatedAt))
            .ToListAsync(cancellationToken);
    }

    public async Task<ServiceResult<WorkspaceResponse>> GetAsync(
        string userId,
        Guid workspaceId,
        CancellationToken cancellationToken = default)
    {
        var workspace = await db.WorkspaceMembers
            .AsNoTracking()
            .Where(m => m.WorkspaceId == workspaceId && m.UserId == userId)
            .Select(m => new WorkspaceResponse(
                m.Workspace.Id,
                m.Workspace.Name,
                m.Workspace.Slug,
                m.Workspace.OwnerId,
                m.Role,
                m.Workspace.CreatedAt))
            .SingleOrDefaultAsync(cancellationToken);

        return workspace is null
            ? ServiceResult<WorkspaceResponse>.Failure(
                ServiceErrorKind.NotFound,
                "Workspace not found.")
            : ServiceResult<WorkspaceResponse>.Success(workspace);
    }
}
