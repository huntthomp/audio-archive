namespace SpotifySync.Service.Data.Models;

public class User
{
    public Guid Id { get; set; }
    public string SpotifyUserId { get; set; } = string.Empty;
    public string AccountStatus { get; set; } = string.Empty;
    public DateTime? LastHistoryUpdate { get; set; } = null;
    public DateTime CreatedAt { get; set; }
}