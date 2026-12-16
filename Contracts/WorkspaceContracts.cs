using ChatRoomDotnet.Models;

namespace ChatRoomDotnet.Contracts;

public sealed record CreateWorkspaceRequest(string? Name, string? Slug);

public sealed record WorkspaceResponse(
    Guid Id,
    string Name,
    string Slug,
    string OwnerId,
    WorkspaceRole Role,
    DateTimeOffset CreatedAt);
