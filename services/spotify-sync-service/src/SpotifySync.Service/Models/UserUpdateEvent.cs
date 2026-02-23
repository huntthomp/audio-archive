using System.Text.Json.Serialization;

namespace SpotifySync.Service.Models;

public record UserUpdatedEvent(
    [property: JsonPropertyName("user_id")] Guid UserId,
    [property: JsonPropertyName("spotify_id")] string SpotifyId,
    [property: JsonPropertyName("status")] string Status
);