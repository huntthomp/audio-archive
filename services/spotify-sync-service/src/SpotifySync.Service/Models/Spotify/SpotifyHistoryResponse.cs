using System.Text.Json;
using System.Text.Json.Serialization;


namespace SpotifySync.Service.Models.Spotify;

public record SpotifyPlayHistoryResponse(
    [property: JsonPropertyName("limit")] int Limit,
    [property: JsonPropertyName("cursors")] Cursors Cursors,
    [property: JsonPropertyName("items")] PlayHistoryObject[] Tracks
);

