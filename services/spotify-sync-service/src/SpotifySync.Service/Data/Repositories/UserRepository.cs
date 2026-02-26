using Microsoft.EntityFrameworkCore;
using SpotifySync.Service.Data.Models;

namespace SpotifySync.Service.Data.Repositories;

public class UserRepository
{
    private readonly AppDbContext _db;

    public UserRepository(AppDbContext db)
    {
        _db = db;
    }

    public async Task<User?> GetUserAsync(Guid id)
    {
        return await _db.Users
            .FromSqlRaw("SELECT * FROM spotify_sync.users WHERE id = {0}", id)
            .FirstOrDefaultAsync();
    }

    public async Task<User[]> GetUsersByLastHistoryUpdate(TimeSpan timeSpan)
    {
        return await _db.Users
            .FromSqlRaw("SELECT * FROM spotify_sync.users WHERE last_history_update IS NULL OR last_history_update + {0} <= now()", timeSpan)
            .ToArrayAsync();
    }

    public async Task UpsertUserAsync(User user)
    {
        await _db.Database.ExecuteSqlRawAsync("""
            INSERT INTO spotify_sync.users (id, spotify_user_id, account_status)
            VALUES ({0}, {1}, {2})
            ON CONFLICT (id) DO UPDATE SET
                spotify_user_id = EXCLUDED.spotify_user_id,
                account_status = EXCLUDED.account_status
            """, user.Id, user.SpotifyUserId, user.AccountStatus);
    }
}