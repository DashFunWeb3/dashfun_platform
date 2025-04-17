package telegram

import (
	"context"
	"fmt"
	"github.com/dashfun_web3/usercenter/internal/conf"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.uber.org/zap"
	"sync"
)

var once sync.Once
var inst *TGBot

type TGBot struct {
	bot *bot.Bot
}

func Get() *TGBot {
	once.Do(func() {
		opts := []bot.Option{
			//bot.WithDefaultHandler(defaultHandler),
		}

		botToken := conf.RC().TelegramCfg.Token

		b, err := bot.New(botToken, opts...)
		if err != nil {
			panic(err)
		}

		b.RegisterHandler(bot.HandlerTypeMessageText, "/p-chat-id", bot.MatchTypePrefix, printChatIdHandler)

		inst = &TGBot{
			bot: b,
		}
		//go b.Start(context.Background())
	})
	return inst
}

func defaultHandler(ctx context.Context, b *bot.Bot, update *models.Update) {

}

func printChatIdHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	zap.S().Infow("print chat:", "chat", update.Message.Chat)
	return
}

func (t *TGBot) GetUserPhotoFilePath(userId int64) string {
	tgbot := t.bot
	photos, err := tgbot.GetUserProfilePhotos(context.TODO(), &bot.GetUserProfilePhotosParams{
		UserID: userId,
		Limit:  1,
	})
	if err != nil || photos.TotalCount == 0 {
		//没有头像
		return ""
	} else {
		fileId := photos.Photos[0][0].FileID
		file, err := tgbot.GetFile(context.TODO(), &bot.GetFileParams{
			FileID: fileId,
		})

		if err != nil {
			//头像获取失败
			return ""
		} else {
			photoUrl := file.FilePath
			return photoUrl
		}
	}
}

func (t *TGBot) GetUserPhotoUrlByFile(file string) string {
	return fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", conf.RC().TelegramCfg.Token, file)
}

func (t *TGBot) GetUserPhotoUrl(userId int64) string {
	path := t.GetUserPhotoFilePath(userId)
	if path == "" {
		return ""
	} else {
		return t.GetUserPhotoUrlByFile(path)
	}
}
