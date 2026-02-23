using Hangfire;
using Hangfire.Dashboard;
using Hangfire.PostgreSql;
using Microsoft.EntityFrameworkCore;
using Newtonsoft.Json;
using RabbitMQ.Client;
using SpotifySync.Service.Data;
using SpotifySync.Service.EventConsumers;
using SpotifySync.Service.Repositories;


JsonConvert.DefaultSettings = () => new JsonSerializerSettings { MaxDepth = 128 };

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddControllers();

// builder.Services.AddHttpClient("HistoryApi", client =>
// {
//     client.BaseAddress = new Uri(builder.Configuration["HistoryApi__BaseUrl"]);
// });

builder.Services.AddScoped<UserHistoryScheduler>();

builder.Services.AddDbContext<AppDbContext>(options =>
    options.UseNpgsql(builder.Configuration.GetConnectionString("PostgresConnection")));
builder.Services.AddScoped<UserRepository>();
//builder.Services.AddScoped<UserHistoryWorker>();

builder.Services.AddHangfire(config => config
    .SetDataCompatibilityLevel(CompatibilityLevel.Version_180)
    .UseSimpleAssemblyNameTypeSerializer()
    .UseRecommendedSerializerSettings()
    .UsePostgreSqlStorage(options =>
        options.UseNpgsqlConnection(builder.Configuration.GetConnectionString("HangfireConnection"))
    ));

builder.Services.AddHangfireServer(options =>
{
    options.WorkerCount = 10;
    options.Queues = ["critical", "default", "low"];
});

builder.Services.AddSingleton(sp => new ConnectionFactory
{
    HostName = builder.Configuration.GetSection("RabbitMq")["Host"] ?? "rabbitmq",
    UserName = builder.Configuration.GetSection("RabbitMq")["Username"] ?? "guest",
    Password = builder.Configuration.GetSection("RabbitMq")["Password"] ?? "guest"
});


builder.Services.AddHostedService<UserEventConsumer>();


var app = builder.Build();

app.UseRouting();
//app.UseAuthorization();
app.MapControllers();

app.UseHangfireDashboard("/hangfire", new DashboardOptions
{
    Authorization = [new AllowAllDashboardFilter()]
});

RecurringJob.AddOrUpdate<UserHistoryScheduler>(
    "user-history-scheduler",
    x => x.Run(),
    Cron.Hourly);

app.Run();

// Developement workaround to allow all web traffic to access hangfire dashboard
class AllowAllDashboardFilter : IDashboardAuthorizationFilter
{
    public bool Authorize(DashboardContext context) => true;
}