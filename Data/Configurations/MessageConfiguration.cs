using ChatRoomDotnet.Models;
using ChatRoomDotnet.Data.Converters;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;

namespace ChatRoomDotnet.Data.Configurations;

public class MessageConfiguration : IEntityTypeConfiguration<Message>
{
    public void Configure(EntityTypeBuilder<Message> builder)
    {
        builder.HasKey(m => m.Id);

        builder.Property(m => m.Content).IsRequired().HasMaxLength(4000);
        builder.Property(m => m.CreatedAt).HasConversion<DateTimeOffsetToUtcTicksConverter>();

        // Channel timeline: WHERE ChannelId = ... ORDER BY CreatedAt.
        builder.HasIndex(m => new { m.ChannelId, m.CreatedAt });

        // Topic timeline: WHERE TopicId = ... ORDER BY CreatedAt.
        builder.HasIndex(m => new { m.TopicId, m.CreatedAt });

        builder
            .HasOne(m => m.Sender)
            .WithMany()
            .HasForeignKey(m => m.SenderId)
            .OnDelete(DeleteBehavior.Restrict);
    }
}
