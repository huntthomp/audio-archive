using System.Text;
using System.Text.Json;
using SpotifySync.Service.Models;
using RabbitMQ.Client;
using RabbitMQ.Client.Events;

namespace SpotifySync.Service.EventConsumers;

public abstract class RabbitMQConsumer : BackgroundService
{
    protected abstract string QueueName { get; }
    protected abstract string ExchangeName { get; }
    protected abstract Task HandleMessageAsync(StandardizedEvent? message, CancellationToken stoppingToken);
    private readonly ConnectionFactory _factory;

    public RabbitMQConsumer(ConnectionFactory factory)
    {
        _factory = factory;
    }

    protected override async Task ExecuteAsync(CancellationToken stoppingToken)
    {
        while (!stoppingToken.IsCancellationRequested)
        {
            try
            {

                (var conneciton, var channel) = await CreateConnectionAsync(stoppingToken);

                var consumer = GetConsumer(stoppingToken, channel);

                await channel.BasicConsumeAsync(
                    queue: QueueName,
                    autoAck: false,
                    consumer: consumer,
                    cancellationToken: stoppingToken
                );

                Console.WriteLine("Connected to RabbitMQ, listening for events...");

                await Task.Delay(Timeout.Infinite, stoppingToken);
            }
            catch (OperationCanceledException)
            {
                break; // app is shutting down, exit cleanly
            }
            catch
            {
                Console.WriteLine("RabbitMQ connection failed: {Message}. Retrying in 5 seconds...");
                await Task.Delay(TimeSpan.FromSeconds(5), stoppingToken);
            }
        }

    }

    protected async Task<(IConnection connection, IChannel channel)> CreateConnectionAsync(CancellationToken stoppingToken)
    {
        var connection = await _factory.CreateConnectionAsync(stoppingToken);
        var channel = await connection.CreateChannelAsync(cancellationToken: stoppingToken);


        // Declare main queue
        await channel.QueueDeclareAsync(
            queue: QueueName,
            durable: true,
            exclusive: false,
            autoDelete: false,
            arguments: new Dictionary<string, object?>
            {
                { "x-dead-letter-exchange", "dead-letter." + ExchangeName },
                { "x-dead-letter-routing-key", QueueName }
            },
            cancellationToken: stoppingToken
        );

        await channel.QueueBindAsync(
            queue: QueueName,
            exchange: ExchangeName,
            routingKey: "",
            cancellationToken: stoppingToken
        );

        // Declare dead-letter queue
        await channel.QueueDeclareAsync(
            queue: "dead-letter." + QueueName,
            durable: true,
            exclusive: false,
            autoDelete: false,
            cancellationToken: stoppingToken
        );

        await channel.QueueBindAsync(
            queue: "dead-letter." + QueueName,
            exchange: "dead-letter." + ExchangeName,
            routingKey: QueueName,
            cancellationToken: stoppingToken
        );

        return (connection, channel);
    }

    protected AsyncEventingBasicConsumer GetConsumer(
        CancellationToken stoppingToken,
        IChannel channel)
    {
        var consumer = new AsyncEventingBasicConsumer(channel);
        consumer.ReceivedAsync += async (model, ea) =>
        {
            try
            {
                var body = Encoding.UTF8.GetString(ea.Body.ToArray());
                var message = JsonSerializer.Deserialize<StandardizedEvent>(body);
                await HandleMessageAsync(message, stoppingToken);
                await channel.BasicAckAsync(ea.DeliveryTag, false, stoppingToken);
            }
            catch (OperationCanceledException)
            {
                // app shutting down, don't ack
            }
            catch (Exception ex)
            {
                Console.WriteLine("Failed to process message: " + ex.Message);
                await channel.BasicNackAsync(ea.DeliveryTag, false, requeue: false, stoppingToken);
            }
        };
        return consumer;
    }
}