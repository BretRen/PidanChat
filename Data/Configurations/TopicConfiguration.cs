using ChatRoomDotnet.Models;
using ChatRoomDotnet.Data.Converters;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;

namespace ChatRoomDotnet.Data.Configurations;

public class TopicConfiguration : IEntityTypeConfiguration<Topic>
{
    public void Configure(EntityTypeBuilder<Topic> builder)
    {
        builder.HasKey(t => t.Id);

        builder.Property(t => t.Title).IsRequired().HasMaxLength(120);
        builder.Property(t => t.CreatedAt).HasConversion<DateTimeOffsetToUtcTicksConverter>();

        // Topics are named threads inside a channel.
        builder.HasIndex(t => new { t.ChannelId, t.Title }).IsUnique();

        builder
            .HasOne(t => t.CreatedBy)
            .WithMany()
            .HasForeignKey(t => t.CreatedById)
            .OnDelete(DeleteBehavior.Restrict);

        builder
            .HasMany(t => t.Messages)
            .WithOne(m => m.Topic)
            .HasForeignKey(m => m.TopicId)
            .OnDelete(DeleteBehavior.Restrict);
    }
}
