package command_reply

import (
	"strings"
	"time"

	"github.com/OmineDev/neomega-plugin-sdk/frame"
	"github.com/OmineDev/neomega-plugin-sdk/frame/objectentry"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type component struct{ frame.BasicComponent }

func (c *component) Inject(host frame.ExtendOmega) {
	c.BasicComponent.Inject(host)
	host.AddBackendMenuEntry(&frame.BackendMenuEntry{
		MenuEntry: frame.MenuEntry{
			Triggers: []string{"command-reply"},
			Usage:    "执行命令并显示返回值",
		},
		OnTrigger: func(args []string) {
			command := "time query"
			if len(args) > 0 {
				command = strings.Join(args, " ")
			}
			host.GetGameControl().SendWebSocketCmdNeedResponse(command).
				SetTimeout(5 * time.Second).
				AsyncGetResult(func(output *packet.CommandOutput, err error) {
					if err != nil {
						host.Out().Error.Println(err)
						return
					}
					if output == nil {
						host.Out().Warning.Println("命令没有返回数据")
						return
					}
					host.Out().Info.Printfln("成功次数: %d", output.SuccessCount)
					for _, message := range output.OutputMessages {
						host.Out().Info.Printfln("%s %v", message.Message, message.Parameters)
					}
				})
		},
	})
}

func init() {
	objectentry.Register(func() frame.Component { return &component{} })
}
