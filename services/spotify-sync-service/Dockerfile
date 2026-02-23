FROM mcr.microsoft.com/dotnet/sdk:10.0 AS build
WORKDIR /src

COPY src/SpotifySync.Service/SpotifySync.Service.csproj src/SpotifySync.Service/
RUN dotnet restore src/SpotifySync.Service/SpotifySync.Service.csproj

COPY src/ src/
RUN dotnet publish src/SpotifySync.Service/SpotifySync.Service.csproj -c Release -o /app/publish

FROM mcr.microsoft.com/dotnet/aspnet:10.0 AS runtime
WORKDIR /app

COPY --from=build /app/publish .

ENTRYPOINT ["dotnet", "SpotifySync.Service.dll"]