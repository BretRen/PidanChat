using ChatRoomDotnet.Data;

namespace ChatRoomDotnet.Models;

public enum WorkspaceRole
{
    Owner,
    Admin,
    Member
}

public class Workspace
{
    public Guid Id { get; set; } = Guid.CreateVersion7();

    public required string Name { get; set; }

    public required string Slug { get; set; }

    public required string OwnerId { get; set; }

    public DateTimeOffset CreatedAt { get; set; } = DateTimeOffset.UtcNow;

    public AppUser Owner { get; set; } = null!;

    public ICollection<WorkspaceMember> Members { get; set; } = [];

    public ICollection<Channel> Channels { get; set; } = [];
}

public class WorkspaceMember
{
    public Guid WorkspaceId { get; set; }

    public required string UserId { get; set; }

    public WorkspaceRole Role { get; set; } = WorkspaceRole.Member;

    public DateTimeOffset JoinedAt { get; set; } = DateTimeOffset.UtcNow;

    public Workspace Workspace { get; set; } = null!;

    public AppUser User { get; set; } = null!;
}
