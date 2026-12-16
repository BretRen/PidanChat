using ChatRoomDotnet.Data;

namespace ChatRoomDotnet.Models;

public class Topic
{
    public Guid Id { get; set; } = Guid.CreateVersion7();

    public Guid ChannelId { get; set; }

    public required string Title { get; set; }

    public required string CreatedById { get; set; }

    public bool IsArchived { get; set; }

    public DateTimeOffset CreatedAt { get; set; } = DateTimeOffset.UtcNow;

    public Channel Channel { get; set; } = null!;

    public AppUser CreatedBy { get; set; } = null!;

    public ICollection<Message> Messages { get; set; } = [];
}
