using ChatRoomDotnet.Data;

namespace ChatRoomDotnet.Models;

public class Message
{
    public Guid Id { get; set; } = Guid.CreateVersion7();

    public Guid ChannelId { get; set; }

    public Guid? TopicId { get; set; }

    public required string SenderId { get; set; }

    public required string Content { get; set; }

    public DateTimeOffset CreatedAt { get; set; } = DateTimeOffset.UtcNow;

    public Channel Channel { get; set; } = null!;

    public Topic? Topic { get; set; }

    public AppUser Sender { get; set; } = null!;
}
