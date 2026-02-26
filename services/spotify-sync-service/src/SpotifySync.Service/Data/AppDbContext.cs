using Microsoft.EntityFrameworkCore;
using SpotifySync.Service.Data.Models;

namespace SpotifySync.Service.Data;

public class AppDbContext : DbContext
{
    public AppDbContext(DbContextOptions<AppDbContext> options) : base(options) { }

    public DbSet<User> Users => Set<User>();
    public DbSet<Artist> Artists => Set<Artist>();
    public DbSet<Album> Albums => Set<Album>();
    public DbSet<Track> Tracks => Set<Track>();
    public DbSet<AlbumArtist> AlbumArtists => Set<AlbumArtist>();
    public DbSet<TrackArtist> TrackArtists => Set<TrackArtist>();
    public DbSet<ArtistHistory> ArtistHistory => Set<ArtistHistory>();
    public DbSet<UserHistory> UserHistory => Set<UserHistory>();


    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        // ========================
        // spotify_sync.users
        // ========================
        modelBuilder.Entity<User>(entity =>
        {
            entity.ToTable("users", schema: "spotify_sync");

            entity.HasKey(e => e.Id);

            entity.Property(e => e.Id).HasColumnName("id");
            entity.Property(e => e.SpotifyUserId).HasColumnName("spotify_user_id");
            entity.Property(e => e.AccountStatus).HasColumnName("account_status");
            entity.Property(e => e.LastHistoryUpdate).HasColumnName("last_history_update");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");
        });

        // ========================
        // spotify_data.artists
        // ========================
        modelBuilder.Entity<Artist>(entity =>
        {
            entity.ToTable("artists", schema: "spotify_data");

            entity.HasKey(e => e.Id);

            entity.Property(e => e.Id).HasColumnName("id");
            entity.Property(e => e.SpotifyId).HasColumnName("spotify_id");
            entity.Property(e => e.Name).HasColumnName("name");
            entity.Property(e => e.ImageUrl).HasColumnName("image_url");
            entity.Property(e => e.Genres).HasColumnName("genres");
            entity.Property(e => e.LastUpdated).HasColumnName("last_updated");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasIndex(e => e.SpotifyId).IsUnique();
        });

        // ========================
        // spotify_data.albums
        // ========================
        modelBuilder.Entity<Album>(entity =>
        {
            entity.ToTable("albums", schema: "spotify_data");

            entity.HasKey(e => e.Id);

            entity.Property(e => e.Id).HasColumnName("id");
            entity.Property(e => e.SpotifyId).HasColumnName("spotify_id");
            entity.Property(e => e.Name).HasColumnName("name");
            entity.Property(e => e.ImageUrl).HasColumnName("image_url");
            entity.Property(e => e.ReleaseDate).HasColumnName("release_date");
            entity.Property(e => e.TotalTracks).HasColumnName("total_tracks");
            entity.Property(e => e.LastUpdated).HasColumnName("last_updated");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasIndex(e => e.SpotifyId).IsUnique();
        });

        // ========================
        // spotify_data.tracks
        // ========================
        modelBuilder.Entity<Track>(entity =>
        {
            entity.ToTable("tracks", schema: "spotify_data");

            entity.HasKey(e => e.Id);

            entity.Property(e => e.Id).HasColumnName("id");
            entity.Property(e => e.SpotifyId).HasColumnName("spotify_id");
            entity.Property(e => e.Name).HasColumnName("name");
            entity.Property(e => e.AlbumId).HasColumnName("album_id");
            entity.Property(e => e.DurationMs).HasColumnName("duration_ms");
            entity.Property(e => e.TrackNumber).HasColumnName("track_number");
            entity.Property(e => e.DiskNumber).HasColumnName("disk_number");
            entity.Property(e => e.LastUpdated).HasColumnName("last_updated");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasIndex(e => e.SpotifyId).IsUnique();

            entity.HasOne(e => e.Album)
                  .WithMany(a => a.Tracks)
                  .HasForeignKey(e => e.AlbumId);
        });

        // ========================
        // spotify_data.artist_history
        // ========================
        modelBuilder.Entity<ArtistHistory>(entity =>
        {
            entity.ToTable("artist_history", schema: "spotify_data");

            entity.HasKey(e => e.Id);

            entity.Property(e => e.Id).HasColumnName("id");
            entity.Property(e => e.ArtistId).HasColumnName("artist_id");
            entity.Property(e => e.Name).HasColumnName("name");
            entity.Property(e => e.ImageUrl).HasColumnName("image_url");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasOne(e => e.Artist)
                  .WithMany(a => a.History)
                  .HasForeignKey(e => e.ArtistId);
        });

        // ========================
        // spotify_data.track_artist
        // ========================
        modelBuilder.Entity<TrackArtist>(entity =>
        {
            entity.ToTable("track_artist", schema: "spotify_data");

            entity.HasKey(e => new { e.TrackId, e.ArtistId });

            entity.Property(e => e.TrackId).HasColumnName("track_id");
            entity.Property(e => e.ArtistId).HasColumnName("artist_id");
            entity.Property(e => e.Position).HasColumnName("position");
            entity.Property(e => e.LastUpdated).HasColumnName("last_updated");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasOne(e => e.Track)
                  .WithMany(t => t.TrackArtists)
                  .HasForeignKey(e => e.TrackId);

            entity.HasOne(e => e.Artist)
                  .WithMany(a => a.TrackArtists)
                  .HasForeignKey(e => e.ArtistId);
        });

        // ========================
        // spotify_data.album_artist
        // ========================
        modelBuilder.Entity<AlbumArtist>(entity =>
        {
            entity.ToTable("album_artist", schema: "spotify_data");

            entity.HasKey(e => new { e.AlbumId, e.ArtistId });

            entity.Property(e => e.AlbumId).HasColumnName("album_id");
            entity.Property(e => e.ArtistId).HasColumnName("artist_id");
            entity.Property(e => e.Position).HasColumnName("position");
            entity.Property(e => e.LastUpdated).HasColumnName("last_updated");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasOne(e => e.Album)
                  .WithMany(a => a.AlbumArtists)
                  .HasForeignKey(e => e.AlbumId);

            entity.HasOne(e => e.Artist)
                  .WithMany(a => a.AlbumArtists)
                  .HasForeignKey(e => e.ArtistId);
        });

        // ========================
        // spotify_sync.user_history
        // ========================
        modelBuilder.Entity<UserHistory>(entity =>
        {
            entity.ToTable("user_history", schema: "spotify_sync");

            // Composite PK
            entity.HasKey(e => new { e.UserId, e.PlayedAt });

            entity.Property(e => e.UserId).HasColumnName("user_id");
            entity.Property(e => e.Track).HasColumnName("track");
            entity.Property(e => e.MsPlayed).HasColumnName("ms_played");
            entity.Property(e => e.PlayedAt).HasColumnName("played_at");
            entity.Property(e => e.CreatedAt).HasColumnName("created_at");

            entity.HasOne(e => e.User)
                  .WithMany()
                  .HasForeignKey(e => e.UserId);

            entity.HasOne(e => e.TrackNavigation)
                  .WithMany()
                  .HasForeignKey(e => e.Track);
        });
    }
}