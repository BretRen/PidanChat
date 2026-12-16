using System.Text.Json.Serialization;
using ChatRoomDotnet.Data;
using ChatRoomDotnet.Endpoints;
using ChatRoomDotnet.Hubs;
using ChatRoomDotnet.Services;
using Microsoft.AspNetCore.Identity;
using Microsoft.EntityFrameworkCore;

var builder = WebApplication.CreateBuilder(args);

var connStr = builder.Configuration.GetConnectionString("DefaultConnection")
    ?? "Data Source=chatroom.db";
builder.Services.AddDbContext<AppDbContext>(opt => opt.UseSqlite(connStr));

builder.Services.AddAuthorization();
builder.Services.AddIdentityApiEndpoints<AppUser>(opt =>
{
    opt.Password.RequiredLength = 6;
    opt.Password.RequireNonAlphanumeric = false;
    opt.Password.RequireUppercase = false;
})
.AddRoles<IdentityRole>()
.AddEntityFrameworkStores<AppDbContext>();

builder.Services.AddScoped<WorkspaceService>();

builder.Services.ConfigureHttpJsonOptions(options =>
{
    // Send WorkspaceRole as "Owner"/"Admin"/"Member" instead of numeric values.
    options.SerializerOptions.Converters.Add(new JsonStringEnumConverter());
});

builder.Services.AddSignalR();
builder.Services.AddCors(opt =>
{
    opt.AddDefaultPolicy(policy =>
        policy.WithOrigins("http://localhost:5173", "http://127.0.0.1:5173")
              .AllowAnyHeader()
              .AllowAnyMethod()
              .AllowCredentials());
});

var app = builder.Build();

app.UseCors();
app.UseAuthentication();
app.UseAuthorization();

app.MapGroup("/api/auth").MapIdentityApi<AppUser>();
app.MapWorkspaceEndpoints();

app.MapHub<ChatHub>("/hubs/chat");
app.MapGet("/api/health", () => Results.Ok(new { status = "ok" }));

app.Run();
