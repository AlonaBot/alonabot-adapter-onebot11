// Package instance 管理 OneBot 11 账号生命周期、连接复核、事件交付和 SDK 能力绑定。
//
// [New] 创建供 SDK 运行时使用的 Adapter；账号配置决定连接与媒体交付方式。
// 每个实例独占连接、读取循环和逐条交付循环；API 请求通过实例内递增的 echo 配对，生命周期由 Stop 管理。
package instance

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/permission/request"
	"github.com/AlonaBot/AlonaBot/sdk/web"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/client"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/inbound"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/outbound"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
	"github.com/AlonaBot/alonabot-adapter-onebot11/perm"
)

// AdapterID 标识 OneBot 11 平台。
const AdapterID = protocol.AdapterID

// eventQueueCapacity 遵循 CONTRACTS §8 的实例接收队列容量。
const eventQueueCapacity = 256

// Adapter 持有进程内的反向实例与群名称缓存，两张表均由 mu 保护。
type Adapter struct {
	metadata  component.Metadata
	mu        sync.Mutex
	instances map[string]*instance
	titles    map[int64]*groupTitle
}

// New 创建 OneBot 11 Adapter，账号身份在 Start 中通过 get_login_info 验证。
func New(metadata component.Metadata) *Adapter {
	return &Adapter{metadata: metadata, instances: make(map[string]*instance), titles: make(map[int64]*groupTitle)}
}

// Registry 登记标准格式、扩展发送、平台动作与只读组合预检。
func (a *Adapter) Registry() *adapter.Registry[*instance] {
	media := adapter.FormatPolicy{Sources: []msg.MediaSourceName{
		msg.SourceHTTPSURL, msg.SourceMediaRef, msg.SourceIncoming, msg.SourceInlineBase64,
	}}
	registry := adapter.NewRegistry[*instance](AdapterID, a.metadata).
		WithCombinations(outbound.CombinationRules()...).
		WithCheck((*instance).CheckMessage).
		Messages(outbound.ExtensionBindings()...).
		Events(inbound.EventDefinitions()...).
		Support(msg.StandardText.Key(), adapter.FormatPolicy{}).
		Support(msg.StandardMention.Key(), adapter.FormatPolicy{}).
		Support(msg.StandardQuote.Key(), adapter.FormatPolicy{}).
		Support(msg.StandardForward.Key(), adapter.FormatPolicy{}).
		Support(msg.StandardImage.Key(), media).
		Support(msg.StandardVideo.Key(), media).
		Support(msg.StandardVoice.Key(), media).
		Support(msg.StandardFile.Key(), media)

	registerActions(registry)
	registry.Permissions(
		permission.Platform(perm.GroupOwner).Implies(permission.Named(perm.GroupAdmin)).LabelKey("permission.group_owner"),
		permission.Platform(perm.GroupAdmin).Implies(permission.ChatAdmin).LabelKey("permission.group_admin"),
		permission.Platform(perm.PrivateFriend).LabelKey("permission.private_friend"),
	)

	return registry
}

// RegisterHTTP 登记反向 WebSocket 路由，升级前校验平台凭证。
func (a *Adapter) RegisterHTTP(routes web.Registrar) {
	routes.HTTP(http.MethodGet, reverseWebSocketPath).
		Permission(request.Check(a.checkReverse)).
		Handle(http.HandlerFunc(a.reverseHTTP))
}

// Start 验证配置、连接和账号，成功后将读取与交付循环交给 Stop 管理。
func (a *Adapter) Start(ctx *adapter.Context) (*instance, error) {
	// 1. 配置原文含凭证，校验错误只返回字段名。
	config, err := parseConfig(ctx.ConfigJSON)
	if err != nil {
		return nil, err
	}

	// 2. 读取循环先就绪，才能在同一连接上等待登录 API 的 echo 响应。
	lifetime, cancel := context.WithCancel(context.WithoutCancel(ctx))
	receiveCtx, cancelReceive := context.WithCancel(lifetime)
	i := &instance{
		config: config, core: ctx.Core, id: ctx.InstanceID, owner: a,
		ctx: lifetime, cancel: cancel, done: make(chan struct{}),
		receiveCtx: receiveCtx, cancelReceive: cancelReceive,
		deliveryDone: make(chan struct{}), failures: make(chan *errcode.Error, 1),
		events: make(chan receivedEvent, eventQueueCapacity),
	}
	if config.Mode == reverseMode {
		i.account = adapter.Account{ID: config.SelfID}
		i.incoming = make(chan *receiveConnection, 1)
		a.mu.Lock()
		if _, exists := a.instances[i.id]; exists {
			a.mu.Unlock()
			cancel()
			return nil, errcode.AlreadyExists.New("instance already exists")
		}
		a.instances[i.id] = i
		a.mu.Unlock()
		i.remove = func() { a.mu.Lock(); delete(a.instances, i.id); a.mu.Unlock() }
		i.reportConnection(errAwaitingConnection)
		go i.deliverEvents()
		go i.maintainReverse()
		return i, nil
	}
	conn, err := config.Dial(ctx)
	if err != nil {
		cancel()
		return nil, err
	}
	source := i.newReceiveConnection(conn)
	i.conn = source
	i.startRead(source)
	account, err := i.login(ctx, source)
	if err != nil {
		cancel()
		_ = conn.CloseNow()
		<-source.readDone // Start 失败不启动交付与重连，先收回唯一的读取循环。
		_ = i.media.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errcode.Unavailable.New(config.SafeError(err).Error())
	}
	i.account = account
	i.publishLogin(source, account)
	source.valid = true
	close(source.checked) // 先发布账号复核结果，再让交付循环消费该连接的上报。

	// 3. 登录成功后才启动生命周期管理，Start 失败由 Core 决定是否重试。
	go i.deliverEvents()
	go i.maintainConnection(source)
	slog.Debug("connected onebot websocket", "adapter_instance_id", i.id, "url", config.SafeURL)
	return i, nil
}

// Instance 暴露账号实例的方法集，供公开入口保留泛型 Adapter 的静态分发信息。
type Instance = instance

// instance 由 mu 保护当前连接、echo 序号和连接内的请求状态；account 在 Start 返回前写入，之后只读。
// 读取循环唯一写入 events；交付循环按连接的账号复核结果消费上报。
// receiveCtx 控制平台读写与交付；致命故障先结束这些操作，再用 ctx 报告故障，Stop 可取消两者。
type instance struct {
	owner         *Adapter
	config        connectionConfig
	core          adapter.Core
	id            string
	account       adapter.Account
	ctx           context.Context // 生命周期上下文；故障报告完成后由生命周期循环取消。
	cancel        context.CancelFunc
	receiveCtx    context.Context // 平台收发上下文；致命故障可先于生命周期报告结束它。
	cancelReceive context.CancelFunc
	done          chan struct{}       // 生命周期循环回收读与交付循环并完成故障报告后关闭。
	deliveryDone  chan struct{}       // 交付循环退出时关闭，生命周期循环等待其收尾。
	failures      chan *errcode.Error // 容量为 1，保留首个致命故障供生命周期循环报告。
	events        chan receivedEvent  // 生命周期内保持打开，退出由 receiveCtx 通知。
	ignored       uint64              // 仅交付循环累加当前实例忽略的上报数。
	dropped       uint64              // 由读取循环累加，受 mu 保护。

	incoming    chan *receiveConnection // 仅反向模式使用；HTTP 握手交给唯一的连接管理循环。
	remove      func()                  // 仅反向模式设置；Stop 从 Adapter 的实例表注销自己。
	displayName string                  // mu 保护反向连接登录后取得的昵称。
	mu          sync.Mutex
	conn        *receiveConnection
	media       client.InlineMedia // 上报中的 Base64 媒体，实例停止时删除。
	nextEcho    uint64
}

// Account 返回绑定账号；反向连接验证后补充平台昵称。
func (i *instance) Account() adapter.Account {
	i.mu.Lock()
	defer i.mu.Unlock()
	account := i.account
	if i.displayName != "" {
		account.DisplayName = i.displayName
	}
	return account
}

// Stop 取消退避、握手、读取和交付，等待全部循环与故障报告结束后返回。
func (i *instance) Stop(context.Context) error {
	if i.remove != nil {
		i.remove()
	}
	i.cancel()
	i.stopReceive()
	<-i.done
	return i.media.Close()
}

// stopReceive 取消平台收发并关闭当前连接，生命周期循环继续等待交付和故障报告结束。
func (i *instance) stopReceive() {
	i.cancelReceive()
	i.mu.Lock()
	source := i.conn
	i.mu.Unlock()

	if source != nil {
		if err := source.wire.Conn.CloseNow(); err != nil {
			slog.Debug("onebot websocket shutdown close failed", "adapter_instance_id", i.id, "error", i.config.SafeError(err))
		}
	}
}

// login 查询并校验平台账号，保留调用的取消和平台错误。
func (i *instance) login(ctx context.Context, source *receiveConnection) (adapter.Account, error) {
	var login struct {
		UserID   *int64  `json:"user_id"`
		Nickname *string `json:"nickname"`
	}
	if err := i.exchange(ctx, source, loginInfoAction, nil, &login); err != nil {
		return adapter.Account{}, err
	}
	if login.UserID == nil || *login.UserID <= 0 || login.Nickname == nil {
		return adapter.Account{}, &errcode.Error{Code: errcode.Unavailable, Message: "invalid get_login_info data"}
	}
	return adapter.Account{ID: strconv.FormatInt(*login.UserID, 10), DisplayName: *login.Nickname}, nil
}
