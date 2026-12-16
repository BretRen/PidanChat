using System.Security.Claims;
using ChatRoomDotnet.Contracts;
using ChatRoomDotnet.Extensions;
using ChatRoomDotnet.Services;

namespace ChatRoomDotnet.Endpoints;

public static class WorkspaceEndpoints
{
    public static IEndpointRouteBuilder MapWorkspaceEndpoints(this IEndpointRouteBuilder endpoints)
    {
        var group = endpoints.MapGroup("/api/workspaces").RequireAuthorization();

        group.MapPost("/", CreateAsync);
        group.MapGet("/", ListAsync);
        group.MapGet("/{workspaceId:guid}", GetAsync);

        return endpoints;
    }

    private static async Task<IResult> CreateAsync(
        CreateWorkspaceRequest request,
        ClaimsPrincipal user,
        WorkspaceService workspaces,
        CancellationToken cancellationToken)
    {
        var userId = user.GetUserId();
        if (userId is null)
        {
            return Results.Unauthorized();
        }

        var result = await workspaces.CreateAsync(userId, request, cancellationToken);
        if (!result.Succeeded)
        {
            return ToErrorResult(result);
        }

        var workspace = result.Value!;
        return Results.Created($"/api/workspaces/{workspace.Id}", workspace);
    }

    private static async Task<IResult> ListAsync(
        ClaimsPrincipal user,
        WorkspaceService workspaces,
        CancellationToken cancellationToken)
    {
        var userId = user.GetUserId();
        if (userId is null)
        {
            return Results.Unauthorized();
        }

        return Results.Ok(await workspaces.ListAsync(userId, cancellationToken));
    }

    private static async Task<IResult> GetAsync(
        Guid workspaceId,
        ClaimsPrincipal user,
        WorkspaceService workspaces,
        CancellationToken cancellationToken)
    {
        var userId = user.GetUserId();
        if (userId is null)
        {
            return Results.Unauthorized();
        }

        var result = await workspaces.GetAsync(userId, workspaceId, cancellationToken);
        return result.Succeeded ? Results.Ok(result.Value) : ToErrorResult(result);
    }

    private static IResult ToErrorResult<T>(ServiceResult<T> result) =>
        result.ErrorKind switch
        {
            ServiceErrorKind.Validation => Results.BadRequest(new { error = result.Error }),
            ServiceErrorKind.Conflict => Results.Conflict(new { error = result.Error }),
            ServiceErrorKind.NotFound => Results.NotFound(new { error = result.Error }),
            _ => Results.Problem(result.Error)
        };
}
