using Microsoft.EntityFrameworkCore;
using Npgsql;
using SpotifySync.Service.Data.Models;
using SpotifySync.Service.Models.Spotify;

namespace SpotifySync.Service.Data.Repositories;

public class UserHistoryRepository
{
    private readonly AppDbContext _db;

    public UserHistoryRepository(AppDbContext db)
    {
        _db = db;
    }

    public async Task UpsertUserHistory(User user, PlayHistoryObject[] streams, Cursors cursors, Dictionary<string, long> trackIdMap)
    {
        if (streams.Length == 0) return;

        await using var transaction = await _db.Database.BeginTransactionAsync();

        try
        {
            // Deduplicate on (user_id, played_at) before sending to Postgres
            var relations = streams
                .Select(s => new
                {
                    TrackId = trackIdMap[s.Track.Id],
                    MsPlayed = s.Track.DurationMs,
                    PlayedAt = DateTime.Parse(s.PlayedAt).ToUniversalTime()
                })
                .DistinctBy(r => r.PlayedAt)
                .ToArray();

            var userIds = relations.Select(_ => user.Id).ToArray();
            var trackIds = relations.Select(r => r.TrackId).ToArray();
            var playedAts = relations.Select(r => r.PlayedAt).ToArray();
            var msPlayed = relations.Select(r => r.MsPlayed).ToArray();

            const string sql = """
        INSERT INTO spotify_sync.user_history (user_id, track, ms_played, played_at)
        SELECT *
        FROM unnest(@user_ids::uuid[], @track_ids, @ms_played, @played_ats)
            AS t(user_id, track, ms_played, played_at)
        ON CONFLICT (user_id, played_at)
        DO NOTHING
        RETURNING *;
        """;

            await _db.UserHistory
                .FromSqlRaw(sql,
                    new NpgsqlParameter("user_ids", userIds),
                    new NpgsqlParameter("track_ids", trackIds),
                    new NpgsqlParameter("ms_played", msPlayed),
                    new NpgsqlParameter("played_ats", playedAts))
                .ToArrayAsync();

            await UpdateLastHistoryUpdate(user, cursors);

            await transaction.CommitAsync();
        }
        catch
        {
            await transaction.RollbackAsync();
            throw;
        }
    }

    public async Task UpdateLastHistoryUpdate(User user, Cursors cursors)
    {
        var lastUpdate = DateTimeOffset
            .FromUnixTimeMilliseconds(long.Parse(cursors.After))
            .UtcDateTime;

        await _db.Database.ExecuteSqlRawAsync("""
            UPDATE spotify_sync.users
            SET last_history_update = {0}
            WHERE id = {1}
            """,
            lastUpdate,
            user.Id);
    }
}