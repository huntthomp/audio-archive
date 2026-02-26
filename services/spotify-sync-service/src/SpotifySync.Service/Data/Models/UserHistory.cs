namespace SpotifySync.Service.Data.Models;

public class UserHistory
{
    public Guid UserId { get; set; }
    public User User { get; set; } = null!;

    public long Track { get; set; }
    public Track TrackNavigation { get; set; } = null!;

    public int MsPlayed { get; set; }

    public DateTime PlayedAt { get; set; }   // timestamptz (UTC)

    public DateTime CreatedAt { get; set; }
}