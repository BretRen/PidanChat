# ChatRoom 架构设计

本文说明当前后端的数据模型、权限边界、创建工作区（Workspace）的实现方式，以及如何在此基础上继续实现 Channel / Topic / Message。前端只提供静态页面骨架，业务功能按你的要求全部留给后续实现。

## 1. 代码地图

| 路径 | 职责 |
| --- | --- |
| `Models/` | 领域实体：`Workspace`、`WorkspaceMember`、`Channel`、`ChannelMember`、`Topic`、`Message` |
| `Data/AppDbContext.cs` | EF Core 上下文，注册 DbSet 并应用实体配置 |
| `Data/Configurations/` | 每个实体的主键、外键、长度、索引和级联行为 |
| `Data/Converters/` | SQLite 可排序的 UTC 时间转换器 |
| `Contracts/` | HTTP 请求/响应 DTO |
| `Services/WorkspaceService.cs` | 工作区创建、列表、详情业务逻辑 |
| `Endpoints/WorkspaceEndpoints.cs` | `/api/workspaces` Minimal API 路由 |
| `Extensions/ClaimsPrincipalExtensions.cs` | 从当前登录用户 Claims 中取用户 ID |
| `Hubs/ChatHub.cs` | SignalR Hub（目前仍是占位实现） |
| `Migrations/` | EF Core 迁移；最新迁移为 `AddWorkspaceChannelTopicMessage` |
| `frontend/` | SvelteKit + Tailwind CSS + DaisyUI 静态落地页骨架，未接业务 API |

建议后续继续按 `Models → Contracts → Services → Endpoints → Hub` 的顺序添加功能，避免把业务逻辑写进 Minimal API 的 lambda 或 Hub 方法中。

## 2. 数据模型

```mermaid
erDiagram
    AppUser ||--o{ WorkspaceMember : "joins"
    Workspace ||--o{ WorkspaceMember : "has"
    AppUser ||--o{ Workspace : "owns"
    Workspace ||--o{ Channel : "contains"
    Channel ||--o{ ChannelMember : "private access"
    Channel ||--o{ Topic : "contains"
    AppUser ||--o{ Channel : "creates"
    Channel ||--o{ Message : "contains"
    Topic ||--o{ Message : "optional thread"
    AppUser ||--o{ Message : "sends"
```

### Workspace（工作室 / 服务器）

| 字段 | 说明 |
| --- | --- |
| `Id` | UUIDv7 主键；按时间递增，写入索引更友好 |
| `Name` | 显示名称，最长 80 |
| `Slug` | 全局唯一短标识，最长 48 |
| `OwnerId` | 所有者用户 ID，指向 `AspNetUsers.Id`，删除时限制 |
| `CreatedAt` | 创建时间（UTC） |

所有者身份同时存在于 `Workspace.OwnerId` 和 Owner 的 `WorkspaceMember.Role` 中。这种冗余让“查所有者”和“按成员角色鉴权”都很直接，但后续实现转让所有权或移除成员时，**必须在同一个事务里同步两处**，并保证工作区始终恰好有一个 Owner。`WorkspaceService.CreateAsync` 已经在创建时同时写入这两处。

### WorkspaceMember（工作区成员）

| 字段 | 说明 |
| --- | --- |
| `(WorkspaceId, UserId)` | 复合主键，一个用户在一个工作区只能有一条成员记录 |
| `Role` | `Owner` / `Admin` / `Member`，数据库中保存为字符串 |
| `JoinedAt` | 加入时间 |

`UserId` 上有索引，用于“我的工作区”查询。注意：这里的 `Role` 是工作区内的角色，和 ASP.NET Identity 的全局角色（`AspNetRoles`）不是同一个概念，后续不要把两者混用。

### Channel（频道）

| 字段 | 说明 |
| --- | --- |
| `Id` | UUIDv7 主键 |
| `WorkspaceId` | 所属工作区，必填 |
| `Name` | 频道名，最长 80；`(WorkspaceId, Name)` 唯一 |
| `Description` | 可选描述，最长 500 |
| `IsPrivate` | 是否私有频道 |
| `CreatedById` | 创建者，非空 |
| `CreatedAt` | 创建时间 |

当前唯一索引是 SQLite 默认的区分大小写索引。如果产品要求 `General` 和 `general` 不能共存，下一步应给频道加 `NormalizedName` 字段（或在服务层统一规范化名称），而不是只在 UI 上比较字符串。

### ChannelMember（私有频道成员）

公开频道默认对所有工作区成员可见，**不需要**为每个成员写 `ChannelMember` 行。私有频道才使用 `ChannelMember` 控制访问：

| 字段 | 说明 |
| --- | --- |
| `(ChannelId, UserId)` | 复合主键 |
| `JoinedAt` | 加入频道的时间 |

创建私有频道时，应在创建频道的同一次 `SaveChanges` 中把创建者加入 `ChannelMembers`。移除私有频道成员时，除了删除这一行，还要考虑断开该用户的 SignalR 分组订阅（见第 6 节）。

### Topic（可选话题线程）

| 字段 | 说明 |
| --- | --- |
| `Id` | UUIDv7 主键 |
| `ChannelId` | 所属频道，必填 |
| `Title` | 话题标题，最长 120；`(ChannelId, Title)` 唯一 |
| `CreatedById` | 创建者 |
| `IsArchived` | 是否归档 |
| `CreatedAt` | 创建时间 |

归档只改变 `IsArchived`，不要直接删除 Topic；删除 Topic 会被 `Messages` 的外键限制阻止，避免历史消息被误删。

### Message（消息）

| 字段 | 说明 |
| --- | --- |
| `Id` | UUIDv7 主键 |
| `ChannelId` | 必填，消息一定属于某个频道 |
| `TopicId` | 可空；为空表示普通频道消息，有值表示话题内回复 |
| `SenderId` | 发送者 |
| `Content` | 正文，最长 4000 |
| `CreatedAt` | 发送时间 |

关键约束：

- 只用 `ChannelId` 过滤就是频道主时间线；用 `TopicId` 过滤就是某个 Topic 的讨论。没有 Topic 的普通消息 `TopicId` 为 `NULL`。
- 当 `TopicId` 有值时，业务层必须校验 `Topic.ChannelId == Message.ChannelId`。数据库外键只能保证 Topic 存在，无法表达“同一个频道”这一跨列约束，因此这必须由 Service 层检查。
- 时间线查询使用两条索引：`(ChannelId, CreatedAt)` 和 `(TopicId, CreatedAt)`。不要只建一条 `(ChannelId, TopicId, CreatedAt)`，否则“只看频道主时间线”的排序会不好利用索引。
- 分页推荐使用 `(CreatedAt, Id)` 作为稳定游标，避免同一毫秒内多条消息在 offset 分页时重复或遗漏。

### 时间戳为什么要转成 ticks

SQLite 的 EF Core provider 不支持在 `ORDER BY` 中直接使用 `DateTimeOffset`，之前按 `Workspace.CreatedAt` 排序时会抛：

`SQLite does not support expressions of type 'DateTimeOffset' in ORDER BY clauses.`

因此业务实体的 `CreatedAt` / `JoinedAt` 统一通过 `DateTimeOffsetToUtcTicksConverter` 以 UTC ticks（`INTEGER`）存储。这样既保留了 DTO 中的 `DateTimeOffset`，又能让消息、成员列表的排序和游标查询在数据库端完成。Identity 自带的 `LockoutEnd` 等字段不受这个转换器影响。

## 3. 权限模型

| 操作 | 需要的权限 |
| --- | --- |
| 查看工作区、列出频道、查看公开频道历史消息 | 是工作区成员 |
| 创建/管理频道、邀请成员 | 工作区 `Owner` 或 `Admin`（这是建议策略，可按产品调整） |
| 访问私有频道 | 是工作区成员 **且** 存在 `ChannelMember` 记录 |
| 访问某个 Topic | 先有权访问其所属 Channel |
| 发送消息 | 有权访问 Channel；若带 `TopicId`，目标 Topic 必须属于同一 Channel 且未归档 |

对外查询建议保持“看不见就返回 404”的一致策略。当前 `WorkspaceService.GetAsync` 用 `WorkspaceMembers` 联合过滤，非成员访问会得到 404，而不是暴露工作区是否存在。

建议下一步增加 `IPermissionService`（Scoped），集中提供：

```csharp
Task<bool> CanAccessWorkspaceAsync(string userId, Guid workspaceId);
Task<bool> CanAccessChannelAsync(string userId, Guid channelId);
Task<bool> CanPostToTopicAsync(string userId, Guid channelId, Guid topicId);
```

HTTP endpoint 和 SignalR Hub 的 `Join*` 方法都必须调用同一套权限判断。SignalR 分组名只是字符串，不是权限边界；任何登录用户都可能尝试传入一个猜到的频道/话题 ID。

## 4. 已实现：创建工作区

### 接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/api/workspaces` | 创建工作区，当前用户自动成为 Owner |
| `GET` | `/api/workspaces` | 当前用户所属的全部工作区 |
| `GET` | `/api/workspaces/{workspaceId}` | 工作区详情；非成员返回 404 |

全部接口都带 `.RequireAuthorization()`，需要 Identity API 发放的 Bearer Token：

```bash
curl -X POST http://localhost:5161/api/auth/login?useCookies=false \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"Password123!"}'

curl -X POST http://localhost:5161/api/workspaces \
  -H "Authorization: Bearer <accessToken>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Acme HQ","slug":"acme-hq"}'
```

成功时返回 `201 Created`，`Location` 指向新资源，响应类似：

```json
{
  "id": "01a27854-3143-71fc-846c-0f633b881763",
  "name": "Acme HQ",
  "slug": "acme-hq",
  "ownerId": "3af958ef-20e8-4a7b-ac33-18f1e8674be7",
  "role": "Owner",
  "createdAt": "2026-12-15T06:11:53.2833615+00:00"
}
```

### 请求流程

1. `[RequireAuthorization]` 验证 JWT，`ClaimsPrincipalExtensions.GetUserId` 取出当前用户 ID。
2. Service 对 `Name` 做 `Trim()` 并检查长度（1–80）。
3. `Slug` 统一转小写，检查长度 2–48 和格式 `^[a-z0-9]+(?:-[a-z0-9]+)*$`。
4. 查询 slug 是否已存在；若存在直接返回 409。
5. 构造 `Workspace`，同时构造一条 `WorkspaceMember { Role = Owner }`。
6. 一次 `SaveChangesAsync()` 插入两行，EF Core 会自动放在同一事务中。
7. 返回 `WorkspaceResponse`，包含当前用户在该工作区中的角色。

并发创建相同 slug 时，唯一索引仍是最后防线。Service 捕获 `DbUpdateException` 后会重新查询 slug，以区分“竞争导致的唯一键冲突”和真正的数据库异常；前者返回 409，其他异常继续抛出。这个模式可以复用到后续的频道名和 Topic 名唯一性检查。

对应的代码入口：

- `Services/WorkspaceService.cs` 的 `CreateAsync`
- `Contracts/WorkspaceContracts.cs` 的 `CreateWorkspaceRequest` / `WorkspaceResponse`
- `Endpoints/WorkspaceEndpoints.cs`
- `Program.cs` 中 `MapWorkspaceEndpoints()` 与 `AddScoped<WorkspaceService>()`

### 前端如何接“创建工作区”

前端目前只有静态页面，没有表单或 API 调用。后续可以按这个顺序接：

1. 在某个 `+page.svelte` 或弹窗组件里收集 `name` 和 `slug`。
2. 从登录状态取出 access token，调用 `POST /api/workspaces`。
3. 处理三种结果：`201` 后跳转/刷新列表，`400` 显示校验错误，`409` 提示 slug 冲突。
4. 列表页调用 `GET /api/workspaces`；如果要做“当前工作区”，再调用 `GET /api/workspaces/{id}`。
5. Token 过期时用 Identity refresh endpoint 刷新，再重试一次请求。

注意：当前 `frontend/` 没有 token 存储、登录表单和 API client，这些都是你接下来要实现的部分。Vite 已经把 `/api` 和 `/hubs` 代理到 `http://127.0.0.1:5161`，后端 CORS 也允许 `localhost:5173` 和 `127.0.0.1:5173`。

## 5. 继续实现 Channel / Topic / Message 的顺序

### 第一步：Channel

创建频道接口可以放在 `/api/workspaces/{workspaceId}/channels`：

1. 取当前用户，先确认是工作区成员；创建私有频道前再确认有 Admin/Owner 权限。
2. 校验名称（建议 Trim；长度不超过 80），检查同一工作区重名。
3. 构造 `Channel { WorkspaceId, Name, Description, IsPrivate, CreatedById }`。
4. 如果 `IsPrivate == true`，同一事务内新增 `ChannelMember`，把创建者加进去。
5. 保存后向 `ws:{workspaceId}` 广播“频道已创建”，让工作区侧边栏实时刷新。

列表接口至少要有两种查询：公开频道 + 当前用户所在的私有频道。建议把“可见频道”的过滤写进 Service，不要在 Controller/Endpoint 中拼权限条件。

### 第二步：Topic

创建话题接口可以放在 `/api/channels/{channelId}/topics`：

1. 先调用 Channel 访问权限检查。
2. 校验标题（长度 ≤ 120，建议 Trim），检查同一 Channel 下标题唯一。
3. 写入 `Topic`，返回 DTO。
4. 向 `ch:{channelId}` 广播 `topic-created`。

话题归档用更新接口设置 `IsArchived = true`，不要级联删除消息。

### 第三步：Message

发送消息时按以下顺序执行：

1. 确认 Channel 访问权限；若 `TopicId` 有值，同时查出 Topic 并确认它属于该 Channel、未归档。
2. 写入 `Message`，`SenderId` 必须来自服务端 Claims，不能信任请求体中的发送者字段。
3. 保存成功后再广播。不要先广播后保存，否则数据库失败会产生“幽灵消息”。
4. 带 Topic 的消息可以只推送到 `topic:{topicId}`，再向 `ch:{channelId}` 推一个轻量通知（未读数或最新回复预览），避免频道侧重复渲染完整正文。

建议消息创建接口返回服务端生成的 `Id` 和 `CreatedAt`，前端用它们替换乐观消息。

## 6. SignalR 分组与安全

建议的分组约定：

| 分组 | 用途 |
| --- | --- |
| `ws:{workspaceId}` | 工作区级事件：频道新建、成员变更、在线状态 |
| `ch:{channelId}` | 频道级事件：普通消息、Topic 创建、输入状态 |
| `topic:{topicId}` | 话题级事件：具体 Topic 内的回复 |

当前 `Hubs/ChatHub.cs` 里的 `JoinRoom` / `LeaveRoom` 只是占位，不应继续用于真实业务。在接入前端之前应改成类似：

- `JoinWorkspace(workspaceId)`：先鉴权，再加入 `ws:{id}`。
- `JoinChannel(channelId)`：先鉴权（私有频道要查 `ChannelMembers`），再加入 `ch:{id}`。
- `JoinTopic(topicId)`：先鉴权，再加入 `topic:{id}`。

每个 `Join*` 方法都要重新从 `Context.User` 取用户 ID，**不要接受前端传入的 userId**。成员被移出工作区/私有频道时，除了改数据库，还要把对应的 SignalR 连接从分组中移除；靠客户端主动调用 `Leave*` 不能作为安全手段。连接断开时 SignalR 会自动清理其所有分组，无需手动处理。

客户端通过 `accessTokenFactory` 提供访问令牌，Hub 上的 `[Authorize]` 才有效。浏览器 WebSocket 握手不能直接设置普通 `Authorization` 头，SignalR 客户端会按协议通过查询参数或协商请求传递 token，服务端由认证中间件处理。

其他注意事项：

- Hub 和 HTTP endpoint 共用同一套 `IPermissionService`。
- 广播前先落库，广播异常不应回滚已经成功的消息。
- 返回给客户端的 DTO 不要包含敏感内部字段或任意导航属性，避免循环引用。
- 限制消息长度和发送频率，防止刷屏与超大 payload。
- 如果之后支持删除/编辑消息，需要明确“广播更正”还是“广播删除”，并同步更新未读逻辑。

## 7. 建议的下一步清单

1. 添加 `IPermissionService` 与测试用例，再实现 Channel / Topic / Message 的 Service 和 Endpoints。
2. 为 `JoinChannel` / `JoinTopic` 接入权限校验，替换 `ChatHub.JoinRoom`。
3. 给 Channel 和 Topic 增加大小写不敏感的唯一性方案（若产品需要）。
4. 实现所有权转让、成员移除，并保证 `Workspace.OwnerId` 与 Owner 成员记录始终一致。
5. 给消息时间线加分页游标 `(CreatedAt, Id)`，避免 offset 分页重复。
6. 为工作区创建、slug 冲突、非成员访问和私有频道访问写集成测试。
7. 在 `frontend/` 里添加登录/注册表单、API client、工作区切换和创建弹窗；当前 Header 的 Login / Register 指向静态占位页。
8. 部署前补齐限流、审计日志、数据备份，并明确是否在启动时自动执行迁移（当前需要手动 `dotnet ef database update`）。
