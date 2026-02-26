namespace SpotifySync.Service.Data.Models;

public class TrackArtist
{
    public long TrackId { get; set; }
    public Track Track { get; set; } = null!;

    public long ArtistId { get; set; }
    public Artist Artist { get; set; } = null!;

    public int Position { get; set; }

    public DateTime LastUpdated { get; set; }
    public DateTime CreatedAt { get; set; }
}