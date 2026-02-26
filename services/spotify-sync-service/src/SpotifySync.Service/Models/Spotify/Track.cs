using System.Text.Json;
using System.Text.Json.Serialization;


namespace SpotifySync.Service.Models.Spotify;

public record Track(
    [property: JsonPropertyName("album")] Album Album,
    [property: JsonPropertyName("artists")] SimpleArtist[] Artists,
    [property: JsonPropertyName("disk_number")] int DiskNumber,
    [property: JsonPropertyName("duration_ms")] int DurationMs,
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("track_number")] int TrackNumber
);

