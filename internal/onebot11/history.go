package onebot11

import (
	"context"

	"github.com/AlonaBot/AlonaBot/sdk/adapter"
	"github.com/AlonaBot/AlonaBot/sdk/history"
	msg "github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/onebot11/inbound"
)

var _ adapter.HistoryReader = (*instance)(nil)

// SupportsHistory 仅为群聊声明历史读取能力，不探测实现端是否提供动作。
func (*instance) SupportsHistory(chatType msg.ChatType) bool { return chatType == msg.ChatGroup }

// PullHistory 通过已复核的连接读取一页群聊历史；转换失败时仍返回有效记录。
func (i *instance) PullHistory(ctx context.Context, q history.PullRequest) (*history.Page, error) {
	return inbound.PullHistory(ctx, q, i.id, i.account.ID, i.call, i.config.safeError)
}
