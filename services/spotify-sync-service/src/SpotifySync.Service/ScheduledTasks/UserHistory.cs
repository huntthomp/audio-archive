public class UserHistoryScheduler
{
    //private readonly IUserRepository _users;

    public UserHistoryScheduler(/*IUserRepository users*/)
    {
        //_users = users;
    }

    public async Task Run()
    {
        Console.WriteLine("Running Scheduler!");
        // var userIds = await _users.GetAllUserIdsAsync();

        // foreach (var userId in userIds)
        // {
        //     BackgroundJob.Enqueue<UserHistoryWorker>(x => x.UpdateUser(userId));
        // }
    }
}

// public class UserHistoryWorker
// {
//     private readonly IHttpClientFactory _httpClientFactory;
//     private readonly IUserRepository _users;

//     public UserHistoryWorker(IHttpClientFactory httpClientFactory, IUserRepository users)
//     {
//         _httpClientFactory = httpClientFactory;
//         _users = users;
//     }

//     public async Task UpdateUser(int userId)
//     {
//         var client = _httpClientFactory.CreateClient("HistoryApi");
//         var history = await client.GetFromJsonAsync<UserHistory>($"/history/{userId}");
//         await _users.UpdateHistoryAsync(userId, history);
//     }
// }