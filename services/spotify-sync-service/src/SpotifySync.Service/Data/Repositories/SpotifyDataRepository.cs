using Microsoft.EntityFrameworkCore;
using Npgsql;
using SpotifySync.Service.Data.Models;
using SpotifySync.Service.Models.Spotify;

namespace SpotifySync.Service.Data.Repositories;

public class SpotifyDataRepository
{
    private readonly AppDbContext _db;

    public SpotifyDataRepository(AppDbContext db)
    {
        _db = db;
    }

    // Single method to handle updating artists, albums, tracks, relations, etc
    public async Task<Dictionary<string, long>> UpsertSpotifyData(Service.Models.Spotify.Track[] tracks)
    {
        await using var transaction = await _db.Database.BeginTransactionAsync();

        try
        {
            var uniqueArtists = tracks
                .SelectMany(t => t.Artists)
                .Concat(tracks.SelectMany(t => t.Album.Artists))
                .DistinctBy(a => a.Id)
                .ToArray();

            var uniqueAlbums = tracks
                .Select(t => t.Album)
                .DistinctBy(a => a.Id)
                .ToArray();

            var dbArtists = await UpsertSimpleArtistsAsync(uniqueArtists);
            var dbAlbums = await UpsertAlbumsAsync(uniqueAlbums);
            var dbTracks = await UpsertTracksAsync(tracks, dbAlbums);

            await UpsertAlbumArtistsAsync(uniqueAlbums, dbAlbums, dbArtists);
            await UpsertTrackArtistsAsync(tracks, dbTracks, dbArtists);

            await transaction.CommitAsync();

            return dbTracks.ToDictionary(t => t.SpotifyId, t => t.Id);
        }
        catch
        {
            await transaction.RollbackAsync();
            throw;
        }
    }

    async Task<Artist[]> UpsertSimpleArtistsAsync(SimpleArtist[] artists)
    {
        var spotifyIds = artists.Select(a => a.Id).ToArray();
        var names = artists.Select(a => a.Name).ToArray();

        const string sql = """
        INSERT INTO spotify_data.artists (spotify_id, name)
        SELECT *
        FROM unnest(@spotify_ids, @names)
            AS t(spotify_id, name)
        ON CONFLICT (spotify_id)
        DO UPDATE SET
            name = EXCLUDED.name,
            last_updated = NOW()
        RETURNING *;
        """;

        return await _db.Artists
            .FromSqlRaw(sql,
                new NpgsqlParameter("spotify_ids", spotifyIds),
                new NpgsqlParameter("names", names))
            .ToArrayAsync();
    }

    public async Task<Models.Album[]> UpsertAlbumsAsync(
        Service.Models.Spotify.Album[] albums)
    {
        var spotifyIds = albums.Select(a => a.Id).ToArray();
        var names = albums.Select(a => a.Name).ToArray();
        var imageUrls = albums.Select(a => a.Images.FirstOrDefault()?.Url).ToArray();
        var releaseDates = albums.Select(a => a.ReleaseDate).ToArray();
        var totalTracks = albums.Select(a => a.TotalTracks).ToArray();

        const string sql = """
        INSERT INTO spotify_data.albums
        (spotify_id, name, image_url, release_date, total_tracks)
        SELECT *
        FROM unnest(@spotify_ids, @names, @image_urls, @release_dates, @total_tracks)
            AS t(spotify_id, name, image_url, release_date, total_tracks)
        ON CONFLICT (spotify_id)
        DO UPDATE SET
            name = EXCLUDED.name,
            image_url = EXCLUDED.image_url,
            release_date = EXCLUDED.release_date,
            total_tracks = EXCLUDED.total_tracks,
            last_updated = NOW()
        RETURNING *;
        """;

        return await _db.Albums
            .FromSqlRaw(sql,
                new NpgsqlParameter("spotify_ids", spotifyIds),
                new NpgsqlParameter("names", names),
                new NpgsqlParameter("image_urls", imageUrls),
                new NpgsqlParameter("release_dates", releaseDates),
                new NpgsqlParameter("total_tracks", totalTracks))
            .ToArrayAsync();
    }

    public async Task<Models.Track[]> UpsertTracksAsync(
        Service.Models.Spotify.Track[] tracks,
        Models.Album[] dbAlbums)
    {
        var albumIdMap = dbAlbums.ToDictionary(a => a.SpotifyId, a => a.Id);

        var spotifyIds = tracks.Select(t => t.Id).ToArray();
        var names = tracks.Select(t => t.Name).ToArray();
        var albumIds = tracks.Select(t => albumIdMap[t.Album.Id]).ToArray();
        var duration = tracks.Select(t => t.DurationMs).ToArray();
        var trackNumbers = tracks.Select(t => t.TrackNumber).ToArray();
        var diskNumbers = tracks.Select(t => t.DiskNumber).ToArray();

        const string sql = """
        INSERT INTO spotify_data.tracks
        (spotify_id, name, album_id, duration_ms, track_number, disk_number)
        SELECT *
        FROM unnest(@spotify_ids, @names, @album_ids, @duration_ms, @track_numbers, @disk_numbers)
            AS t(spotify_id, name, album_id, duration_ms, track_number, disk_number)
        ON CONFLICT (spotify_id)
        DO UPDATE SET
            name = EXCLUDED.name,
            album_id = EXCLUDED.album_id,
            duration_ms = EXCLUDED.duration_ms,
            track_number = EXCLUDED.track_number,
            disk_number = EXCLUDED.disk_number,
            last_updated = NOW()
        RETURNING *;
        """;

        return await _db.Tracks
            .FromSqlRaw(sql,
                new NpgsqlParameter("spotify_ids", spotifyIds),
                new NpgsqlParameter("names", names),
                new NpgsqlParameter("album_ids", albumIds),
                new NpgsqlParameter("duration_ms", duration),
                new NpgsqlParameter("track_numbers", trackNumbers),
                new NpgsqlParameter("disk_numbers", diskNumbers))
            .ToArrayAsync();
    }

    async Task<AlbumArtist[]> UpsertAlbumArtistsAsync(
        Service.Models.Spotify.Album[] albums,
        Models.Album[] dbAlbums,
        Models.Artist[] dbArtists)
    {
        var albumIdMap = dbAlbums.ToDictionary(a => a.SpotifyId, a => a.Id);
        var artistIdMap = dbArtists.ToDictionary(a => a.SpotifyId, a => a.Id);

        // Flatten album->artists with position, deduplicate on (album_id, artist_id)
        var relations = albums
            .SelectMany(a => a.Artists.Select((artist, idx) => new
            {
                AlbumId = albumIdMap[a.Id],
                ArtistId = artistIdMap[artist.Id],
                Position = idx
            }))
            .DistinctBy(r => (r.AlbumId, r.ArtistId))
            .ToArray();

        var albumIds = relations.Select(r => r.AlbumId).ToArray();
        var artistIds = relations.Select(r => r.ArtistId).ToArray();
        var positions = relations.Select(r => r.Position).ToArray();

        const string sql = """
        INSERT INTO spotify_data.album_artist (album_id, artist_id, position)
        SELECT *
        FROM unnest(@album_ids, @artist_ids, @positions)
            AS t(album_id, artist_id, position)
        ON CONFLICT (album_id, artist_id)
        DO UPDATE SET
            position = EXCLUDED.position,
            last_updated = NOW()
        RETURNING *;
        """;

        return await _db.AlbumArtists
            .FromSqlRaw(sql,
                new NpgsqlParameter("album_ids", albumIds),
                new NpgsqlParameter("artist_ids", artistIds),
                new NpgsqlParameter("positions", positions))
            .ToArrayAsync();
    }

    async Task<TrackArtist[]> UpsertTrackArtistsAsync(
        Service.Models.Spotify.Track[] tracks,
        Models.Track[] dbTracks,
        Models.Artist[] dbArtists)
    {
        var trackIdMap = dbTracks.ToDictionary(t => t.SpotifyId, t => t.Id);
        var artistIdMap = dbArtists.ToDictionary(a => a.SpotifyId, a => a.Id);

        // Flatten track->artists with position, deduplicate on (track_id, artist_id)
        var relations = tracks
            .SelectMany(t => t.Artists.Select((artist, idx) => new
            {
                TrackId = trackIdMap[t.Id],
                ArtistId = artistIdMap[artist.Id],
                Position = idx
            }))
            .DistinctBy(r => (r.TrackId, r.ArtistId))
            .ToArray();

        var trackIds = relations.Select(r => r.TrackId).ToArray();
        var artistIds = relations.Select(r => r.ArtistId).ToArray();
        var positions = relations.Select(r => r.Position).ToArray();

        const string sql = """
        INSERT INTO spotify_data.track_artist (track_id, artist_id, position)
        SELECT *
        FROM unnest(@track_ids, @artist_ids, @positions)
            AS t(track_id, artist_id, position)
        ON CONFLICT (track_id, artist_id)
        DO UPDATE SET
            position = EXCLUDED.position,
            last_updated = NOW()
        RETURNING *;
        """;

        return await _db.TrackArtists
            .FromSqlRaw(sql,
                new NpgsqlParameter("track_ids", trackIds),
                new NpgsqlParameter("artist_ids", artistIds),
                new NpgsqlParameter("positions", positions))
            .ToArrayAsync();
    }
}