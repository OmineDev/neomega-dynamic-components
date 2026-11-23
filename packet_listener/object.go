package packet_listener

import (
	"github.com/OmineDev/neomega-plugin-sdk/frame"
	"github.com/OmineDev/neomega-plugin-sdk/frame/objectentry"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type component struct{ frame.BasicComponent }

func (c *component) Inject(host frame.ExtendOmega) {
	c.BasicComponent.Inject(host)
	host.GetGameListener().SetTypedPacketCallback(packet.IDText, func(value packet.Packet) {
		text, ok := value.(*packet.Text)
		if !ok || text.TextType != packet.TextTypeChat {
			return
		}
		host.Out().Info.Printfln("收到聊天: %s: %s", text.SourceName, text.Message)
	}, true)
}

func init() {
	objectentry.Register(func() frame.Component { return &component{} })
}
