namespace SpotifySync.Service.Data.Models;

public class Artist
{
    public long Id { get; set; }

    public string SpotifyId { get; set; } = null!;

    public string Name { get; set; } = null!;

    public string? ImageUrl { get; set; }

    public string[]? Genres { get; set; }

    public DateTime LastUpdated { get; set; }

    public DateTime CreatedAt { get; set; }

    public ICollection<TrackArtist> TrackArtists { get; set; } = new List<TrackArtist>();
    public ICollection<AlbumArtist> AlbumArtists { get; set; } = new List<AlbumArtist>();
    public ICollection<ArtistHistory> History { get; set; } = new List<ArtistHistory>();
}