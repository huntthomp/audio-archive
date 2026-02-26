using System.Text.Json;
using System.Text.Json.Serialization;


namespace SpotifySync.Service.Models.Spotify;

public record PlayHistoryObject(
    [property: JsonPropertyName("track")] Track Track,
    [property: JsonPropertyName("played_at")] string PlayedAt
// Context field not used
);

