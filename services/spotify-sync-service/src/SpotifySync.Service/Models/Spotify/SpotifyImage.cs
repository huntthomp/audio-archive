using System.Text.Json;
using System.Text.Json.Serialization;


namespace SpotifySync.Service.Models.Spotify;

public record SpotifyImage(
    [property: JsonPropertyName("url")] string Url,
    [property: JsonPropertyName("width")] int Width,
    [property: JsonPropertyName("height")] int Height
);

