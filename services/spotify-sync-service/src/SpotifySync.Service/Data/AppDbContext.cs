using Microsoft.EntityFrameworkCore;
using SpotifySync.Service.Data.Models;

namespace SpotifySync.Service.Data;

public class AppDbContext : DbContext
{
    public AppDbContext(DbContextOptions<AppDbContext> options) : base(options) { }

    public DbSet<User> Users => Set<User>();

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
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
    }
}