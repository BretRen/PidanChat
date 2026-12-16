using Microsoft.EntityFrameworkCore.Storage.ValueConversion;

namespace ChatRoomDotnet.Data.Converters;

/// <summary>
/// Stores a UTC DateTimeOffset as a sortable integer.
/// SQLite cannot ORDER BY DateTimeOffset values stored as text, so using UTC ticks keeps
/// timeline queries (messages, members) database-side and index-friendly.
/// </summary>
public sealed class DateTimeOffsetToUtcTicksConverter : ValueConverter<DateTimeOffset, long>
{
    public DateTimeOffsetToUtcTicksConverter()
        : base(
            value => value.UtcDateTime.Ticks,
            value => new DateTimeOffset(value, TimeSpan.Zero))
    {
    }
}
