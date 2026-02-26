using System.Text.Json;
using SpotifySync.Service.Models;
using RabbitMQ.Client;
using SpotifySync.Service.Data.Repositories;
using SpotifySync.Service.Data.Models;

namespace SpotifySync.Service.EventConsumers;

public class UserEventConsumer(ConnectionFactory factory, IServiceProvider sp) : RabbitMQConsumer(factory)
{
    protected override string QueueName => "spotify-sync-service.user.events";
    protected override string ExchangeName => "user.events";

    protected override async Task HandleMessageAsync(StandardizedEvent? message, CancellationToken stoppingToken)
    {
        using var scope = sp.CreateScope();
        var userRepo = scope.ServiceProvider.GetRequiredService<UserRepository>();

        switch (message?.EventType)
        {
            case "user.updated":
                var userUpdatedEvent = message.Data.Deserialize<UserUpdatedEvent>()
                    ?? throw new InvalidOperationException("Failed to deserialize UserUpdatedEvent");

                var user = new User
                {
                    Id = userUpdatedEvent.UserId,
                    SpotifyUserId = userUpdatedEvent.SpotifyId,
                    AccountStatus = userUpdatedEvent.Status
                };

                await userRepo.UpsertUserAsync(user);
                Console.WriteLine("User updated: " + userUpdatedEvent?.UserId);
                Console.WriteLine("User spotify id: " + userUpdatedEvent?.SpotifyId);
                // do work...
                break;

            default:
                Console.WriteLine("Unknown event type: " + message?.EventType);
                break;
        }
    }
}