package repeater

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/OmineDev/neomega-plugin-sdk/frame"
	"github.com/OmineDev/neomega-plugin-sdk/frame/objectentry"
)

type config struct {
	Suffix          string   `json:"口癖"`
	Repeater        string   `json:"复读机"`
	Hint            string   `json:"请求输入提示"`
	TerminalTrigger []string `json:"终端触发词"`
	GameTrigger     []string `json:"游戏内触发词"`
	OnStart         string   `json:"启动时提示"`
}

type component struct {
	frame.BasicComponent
	settings config
}

func (c *component) Init(cfg *frame.ComponentConfig, storage frame.StorageAndLogAccess) {
	c.BasicComponent.Init(cfg, storage)
	data, err := json.Marshal(cfg.Configs)
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(data, &c.settings); err != nil {
		panic(err)
	}
	if cfg.Version == "" {
		cfg.Version = "0.0.1"
		c.settings = config{
			Suffix:          "喵喵~ ",
			Repeater:        "2401PT",
			Hint:            "喵? (随便输入点什么)",
			TerminalTrigger: []string{"r", "echo", "repeat"},
			GameTrigger:     []string{"r", "echo", "repeat"},
		}
	}
	if cfg.Version == "0.0.1" {
		cfg.Version = "0.0.2"
		c.settings.OnStart = "扣%v和复读机交互"
		data, err = json.Marshal(c.settings)
		if err != nil {
			panic(err)
		}
		if err = json.Unmarshal(data, &cfg.Configs); err != nil {
			panic(err)
		}
		if err = cfg.Upgrade(); err != nil {
			panic(err)
		}
	}
}

func (c *component) echo(message string) string {
	return fmt.Sprintf("%s: %s%s", c.settings.Repeater, message, c.settings.Suffix)
}

func (c *component) Inject(host frame.ExtendOmega) {
	c.BasicComponent.Inject(host)
	menu := frame.MenuEntry{
		Triggers:     c.settings.GameTrigger,
		ArgumentHint: "[要复读的内容]",
		Usage:        "和复读机互动",
	}
	host.AddGameMenuEntry(&frame.GameMenuEntry{
		MenuEntry: menu,
		OnTrigger: func(chat *frame.GameChat) {
			player, found := host.GetPlayerInteract().GetPlayerKit(chat.Name)
			if !found {
				return
			}
			if len(chat.Msg) > 0 {
				player.Say(c.echo(chat.Msg[0]))
				return
			}
			player.Say(c.settings.Hint)
			player.GetInput(true).AsyncGetResult(func(next *frame.GameChat, err error) {
				if err == nil && next != nil && len(next.Msg) > 0 {
					player.Say(c.echo(next.Msg[0]))
				}
			})
		},
	})
	menu.Triggers = c.settings.TerminalTrigger
	host.AddBackendMenuEntry(&frame.BackendMenuEntry{
		MenuEntry: menu,
		OnTrigger: func(args []string) {
			if len(args) > 0 {
				host.Out().Info.Println(c.echo(args[0]))
				return
			}
			host.Out().Info.Println(c.settings.Hint)
			host.GetTerminalInput().AsyncGetResult(func(next string, err error) {
				if err == nil {
					host.Out().Info.Println(c.echo(strings.TrimSpace(next)))
				}
			})
		},
	})
}

func (c *component) Activate() {
	if len(c.settings.TerminalTrigger) > 0 && c.settings.OnStart != "" {
		c.Frame.Out().Info.Printfln(c.settings.OnStart, c.settings.TerminalTrigger[0])
	}
}

func init() {
	objectentry.Register(func() frame.Component { return &component{} })
}
