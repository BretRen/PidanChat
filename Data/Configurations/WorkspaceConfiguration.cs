using ChatRoomDotnet.Models;
using ChatRoomDotnet.Data.Converters;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;

namespace ChatRoomDotnet.Data.Configurations;

public class WorkspaceConfiguration : IEntityTypeConfiguration<Workspace>
{
    public void Configure(EntityTypeBuilder<Workspace> builder)
    {
        builder.HasKey(w => w.Id);

        builder.Property(w => w.Name).IsRequired().HasMaxLength(80);
        builder.Property(w => w.Slug).IsRequired().HasMaxLength(48);
        builder.Property(w => w.CreatedAt).HasConversion<DateTimeOffsetToUtcTicksConverter>();

        builder.HasIndex(w => w.Slug).IsUnique();

        builder
            .HasOne(w => w.Owner)
            .WithMany()
            .HasForeignKey(w => w.OwnerId)
            .OnDelete(DeleteBehavior.Restrict);

        builder
            .HasMany(w => w.Members)
            .WithOne(m => m.Workspace)
            .HasForeignKey(m => m.WorkspaceId)
            .OnDelete(DeleteBehavior.Cascade);

        builder
            .HasMany(w => w.Channels)
            .WithOne(c => c.Workspace)
            .HasForeignKey(c => c.WorkspaceId)
            .OnDelete(DeleteBehavior.Cascade);
    }
}

public class WorkspaceMemberConfiguration : IEntityTypeConfiguration<WorkspaceMember>
{
    public void Configure(EntityTypeBuilder<WorkspaceMember> builder)
    {
        // A user can be a member of a workspace only once.
        builder.HasKey(m => new { m.WorkspaceId, m.UserId });

        builder.Property(m => m.Role).HasConversion<string>().HasMaxLength(16);
        builder.Property(m => m.JoinedAt).HasConversion<DateTimeOffsetToUtcTicksConverter>();

        // The composite key starts with WorkspaceId, so this index supports "my workspaces" queries.
        builder.HasIndex(m => m.UserId);

        builder
            .HasOne(m => m.User)
            .WithMany()
            .HasForeignKey(m => m.UserId)
            .OnDelete(DeleteBehavior.Cascade);
    }
}
