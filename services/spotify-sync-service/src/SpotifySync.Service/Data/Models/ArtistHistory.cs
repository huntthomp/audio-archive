namespace SpotifySync.Service.Data.Models;

public class ArtistHistory
{
    public long Id { get; set; }

    public long ArtistId { get; set; }
    public Artist Artist { get; set; } = null!;

    public string Name { get; set; } = null!;

    public string? ImageUrl { get; set; }

    public DateTime CreatedAt { get; set; }
}