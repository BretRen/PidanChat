using ChatRoomDotnet.Models;
using ChatRoomDotnet.Data.Converters;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;

namespace ChatRoomDotnet.Data.Configurations;

public class ChannelConfiguration : IEntityTypeConfiguration<Channel>
{
    public void Configure(EntityTypeBuilder<Channel> builder)
    {
        builder.HasKey(c => c.Id);

        builder.Property(c => c.Name).IsRequired().HasMaxLength(80);
        builder.Property(c => c.Description).HasMaxLength(500);
        builder.Property(c => c.CreatedAt).HasConversion<DateTimeOffsetToUtcTicksConverter>();

        // Channel names are unique inside one workspace.
        builder.HasIndex(c => new { c.WorkspaceId, c.Name }).IsUnique();

        builder
            .HasOne(c => c.CreatedBy)
            .WithMany()
            .HasForeignKey(c => c.CreatedById)
            .OnDelete(DeleteBehavior.Restrict);

        builder
            .HasMany(c => c.Members)
            .WithOne(m => m.Channel)
            .HasForeignKey(m => m.ChannelId)
            .OnDelete(DeleteBehavior.Cascade);

        builder
            .HasMany(c => c.Topics)
            .WithOne(t => t.Channel)
            .HasForeignKey(t => t.ChannelId)
            .OnDelete(DeleteBehavior.Cascade);

        builder
            .HasMany(c => c.Messages)
            .WithOne(m => m.Channel)
            .HasForeignKey(m => m.ChannelId)
            .OnDelete(DeleteBehavior.Cascade);
    }
}

public class ChannelMemberConfiguration : IEntityTypeConfiguration<ChannelMember>
{
    public void Configure(EntityTypeBuilder<ChannelMember> builder)
    {
        // Private-channel membership. Its existence is a sufficient access check for that channel.
        builder.HasKey(m => new { m.ChannelId, m.UserId });

        builder.HasIndex(m => m.UserId);
        builder.Property(m => m.JoinedAt).HasConversion<DateTimeOffsetToUtcTicksConverter>();

        builder
            .HasOne(m => m.User)
            .WithMany()
            .HasForeignKey(m => m.UserId)
            .OnDelete(DeleteBehavior.Cascade);
    }
}
