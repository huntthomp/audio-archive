using System.Text.Json.Serialization;


namespace SpotifySync.Service.Models.Spotify;

public record Album(
    [property: JsonPropertyName("total_tracks")] int TotalTracks,
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("images")] SpotifyImage[] Images,
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("release_date")] string ReleaseDate,
    [property: JsonPropertyName("artists")] SimpleArtist[] Artists
);

