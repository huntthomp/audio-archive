namespace SpotifySync.Service.Data.Models;

public class AlbumArtist
{
    public long AlbumId { get; set; }
    public Album Album { get; set; } = null!;

    public long ArtistId { get; set; }
    public Artist Artist { get; set; } = null!;

    public int Position { get; set; }

    public DateTime LastUpdated { get; set; }
    public DateTime CreatedAt { get; set; }
}