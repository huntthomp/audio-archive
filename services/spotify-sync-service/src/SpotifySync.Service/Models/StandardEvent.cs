using System.Text.Json;
using System.Text.Json.Serialization;

namespace SpotifySync.Service.Models;

public record StandardizedEvent(
    [property: JsonPropertyName("event_id")] Guid EventId,
    [property: JsonPropertyName("event_type")] string EventType,
    [property: JsonPropertyName("event_version")] int EventVersion,
    [property: JsonPropertyName("event_timestamp")] string EventTimestamp,
    [property: JsonPropertyName("Source")] string Source,
    [property: JsonPropertyName("data")] JsonElement Data
);