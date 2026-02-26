using System.Net.Http.Headers;
using System.Text.Json;
using Microsoft.AspNetCore.WebUtilities;
using Npgsql.Replication;
using SpotifySync.Service.Data.Models;
using SpotifySync.Service.Models.Spotify;
using SpotifySync.Service.Data.Repositories;
using System.Net;

namespace SpotifySync.Service.Workers;

public class UserHistoryWorker
{
    private readonly IHttpClientFactory _httpClientFactory;
    private readonly UserRepository _users;
    private const string HISTORY_ENDPOINT = "https://api.spotify.com/v1/me/player/recently-played";

    public UserHistoryWorker(IHttpClientFactory httpClientFactory, UserRepository users)
    {
        _httpClientFactory = httpClientFactory;
        _users = users;
    }

    public async Task<SpotifyPlayHistoryResponse?> GetHistoryAsync(User user, string accessToken)
    {
        var client = _httpClientFactory.CreateClient();
        client.DefaultRequestHeaders.Authorization =
            new AuthenticationHeaderValue("Bearer", accessToken);


        DateTime? utcTime = user.LastHistoryUpdate?.ToUniversalTime();

        long? unixMilliseconds = utcTime == null
            ? null
            : new DateTimeOffset(utcTime.Value).ToUnixTimeMilliseconds();

        var param = new Dictionary<string, string?>
        {
            { "limit", "50" },
            { "after", unixMilliseconds == null ? "0" : unixMilliseconds.ToString()}
        };

        var url = new Uri(QueryHelpers.AddQueryString(HISTORY_ENDPOINT, param));

        Console.WriteLine(url);

        var response = await client.GetAsync(url);
        if (response.StatusCode != HttpStatusCode.OK)
        {
            Console.WriteLine(await response.Content.ReadAsStringAsync());
            response.EnsureSuccessStatusCode();
        }
        return await response.Content.ReadFromJsonAsync<SpotifyPlayHistoryResponse>();
    }
}