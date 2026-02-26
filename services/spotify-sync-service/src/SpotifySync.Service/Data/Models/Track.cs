namespace SpotifySync.Service.Data.Models;

public class Track
{
    public long Id { get; set; }

    public string SpotifyId { get; set; } = null!;

    public string Name { get; set; } = null!;

    public long AlbumId { get; set; }
    public Album Album { get; set; } = null!;

    public int DurationMs { get; set; }

    public int TrackNumber { get; set; }

    public int DiskNumber { get; set; }

    public DateTime LastUpdated { get; set; }

    public DateTime CreatedAt { get; set; }

    public ICollection<TrackArtist> TrackArtists { get; set; } = new List<TrackArtist>();
}