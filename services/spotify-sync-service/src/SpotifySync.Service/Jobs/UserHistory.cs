using System.Text;
using System.Text.Json;
using SpotifySync.Service.Data.Models;
using SpotifySync.Service.Data.Repositories;
using SpotifySync.Service.Workers;

namespace SpotifySync.Service.Jobs;

public class UserHistoryOrchestratorJob
{
    private static readonly TimeSpan historyInterval = TimeSpan.FromMinutes(5);
    private readonly IHttpClientFactory _httpClientFactory;
    private readonly UserHistoryWorker _userHistoryWorker;
    private readonly UserRepository _userRepository;
    private readonly SpotifyDataRepository _spotifyDataRepository;
    private readonly UserHistoryRepository _userHistoryRepository;
    public UserHistoryOrchestratorJob(
        IHttpClientFactory httpClientFactory,
        UserHistoryWorker userHistoryWorker,
        UserRepository userRepository,
        SpotifyDataRepository spotifyDataRepository,
        UserHistoryRepository userHistoryRepository)
    {
        _httpClientFactory = httpClientFactory;
        _userHistoryWorker = userHistoryWorker;
        _userRepository = userRepository;
        _userHistoryRepository = userHistoryRepository;
        _spotifyDataRepository = spotifyDataRepository;
        _userHistoryRepository = userHistoryRepository;
    }

    public async Task RunAsync()
    {
        var users = await _userRepository.GetUsersByLastHistoryUpdate(historyInterval);

        var accessTokens = await GetTokensAsync(users);

        await UpdateHistoryAsync(users, accessTokens);
    }

    public async Task<string[]> GetTokensAsync(User[] users)
    {
        var userIds = users.Select(u => u.Id);

        string jsonArr = JsonSerializer.Serialize(userIds);
        var content = new StringContent(jsonArr, Encoding.UTF8, "application/json");

        var client = _httpClientFactory.CreateClient();
        var response = await client.PostAsync("http://auth-service:8080/user/spotify/refresh", content);
        var accessTokens = await response.Content.ReadFromJsonAsync<string[]>();


        if (accessTokens == null || users.Length != accessTokens.Length)
        {
            // Something went wrong when getting refresh tokens
            // TODO: Restructure the json response to give back user id, access token pairs
            // as opposed to a 1D array and relying on index to encode userid
            throw new Exception($"Something went wrong getting user access tokens. Expected {users.Length} but got {accessTokens?.Length}");
        }

        return accessTokens;
    }

    public async Task UpdateHistoryAsync(User[] users, string[] accessTokens)
    {
        // 1. Fetch all user histories in parallel
        var results = await Task.WhenAll(
            users.Select((user, i) => _userHistoryWorker.GetHistoryAsync(user, accessTokens[i]))
        );

        // Zip users with results before filtering so the relationship is preserved
        var successfulResults = users
            .Zip(results, (user, history) => (user, history))
            .Where(r => r.history?.Tracks is { Length: > 0 })
            .ToArray();

        if (successfulResults.Length == 0) return;

        // 2. Extract unique tracks across ALL users and ingest once
        var allTracks = successfulResults
            .SelectMany(r => r.history!.Tracks.Select(i => i.Track))
            .DistinctBy(t => t.Id)
            .ToArray();

        var trackIdMap = await _spotifyDataRepository.UpsertSpotifyData(allTracks);

        // 3. Upsert each user's history with the shared map
        await Task.WhenAll(
            successfulResults.Select(r =>
                _userHistoryRepository.UpsertUserHistory(r.user, r.history!.Tracks, r.history.Cursors, trackIdMap)
            )
        );
    }
}