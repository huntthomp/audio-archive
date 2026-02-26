namespace SpotifySync.Service.Data.Models;

public class Album
{
    public long Id { get; set; }

    public string SpotifyId { get; set; } = null!;

    public string Name { get; set; } = null!;

    public string? ImageUrl { get; set; }

    public string? ReleaseDate { get; set; }

    public int TotalTracks { get; set; }

    public DateTime LastUpdated { get; set; }

    public DateTime CreatedAt { get; set; }

    public ICollection<Track> Tracks { get; set; } = new List<Track>();
    public ICollection<AlbumArtist> AlbumArtists { get; set; } = new List<AlbumArtist>();
}