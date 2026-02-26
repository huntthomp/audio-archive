using System.Text.Json;
using System.Text.Json.Serialization;


namespace SpotifySync.Service.Models.Spotify;

public record Cursors(
    [property: JsonPropertyName("after")] string After,
    [property: JsonPropertyName("before")] string Before
);

