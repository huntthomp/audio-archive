using System.Text.Json.Serialization;

namespace SpotifySync.Service.Models.Spotify;

public record SimpleArtist(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("name")] string Name
);

