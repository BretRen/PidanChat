using ChatRoomDotnet.Data;

namespace ChatRoomDotnet.Models;

public class Channel
{
    public Guid Id { get; set; } = Guid.CreateVersion7();

    public Guid WorkspaceId { get; set; }

    public required string Name { get; set; }

    public string? Description { get; set; }

    public bool IsPrivate { get; set; }

    public required string CreatedById { get; set; }

    public DateTimeOffset CreatedAt { get; set; } = DateTimeOffset.UtcNow;

    public Workspace Workspace { get; set; } = null!;

    public AppUser CreatedBy { get; set; } = null!;

    public ICollection<ChannelMember> Members { get; set; } = [];

    public ICollection<Topic> Topics { get; set; } = [];

    public ICollection<Message> Messages { get; set; } = [];
}

public class ChannelMember
{
    public Guid ChannelId { get; set; }

    public required string UserId { get; set; }

    public DateTimeOffset JoinedAt { get; set; } = DateTimeOffset.UtcNow;

    public Channel Channel { get; set; } = null!;

    public AppUser User { get; set; } = null!;
}
