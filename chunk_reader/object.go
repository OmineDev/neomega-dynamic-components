package chunk_reader

import (
	"math"
	"time"

	"github.com/OmineDev/neomega-plugin-sdk/frame"
	"github.com/OmineDev/neomega-plugin-sdk/frame/objectentry"
)

type component struct{ frame.BasicComponent }

func (c *component) Inject(host frame.ExtendOmega) {
	c.BasicComponent.Inject(host)
	host.AddBackendMenuEntry(&frame.BackendMenuEntry{
		MenuEntry: frame.MenuEntry{
			Triggers: []string{"read-chunk"},
			Usage:    "读取机器人所在区块的方块",
		},
		OnTrigger: func(args []string) {
			go readCurrentBlock(host)
		},
	})
}

func readCurrentBlock(host frame.ExtendOmega) {
	position, _ := host.GetMicroUQHolder().GetBotPosition()
	chunkPos := frame.ChunkPos{
		int32(math.Floor(float64(position.X()) / 16)),
		int32(math.Floor(float64(position.Z()) / 16)),
	}
	result, err := host.GetLowLevelAreaRequester().
		LowLevelRequestChunk(chunkPos).
		AutoDimension().
		X(0).
		Z(0).
		FullY().
		GetResult().
		SetTimeout(10 * time.Second).
		BlockGetResult()
	if err != nil {
		host.Out().Error.Println(err)
		return
	}
	if !result.AllOk() {
		host.Out().Warning.Printfln("区块请求未全部成功: %v", result.AllErrors())
		return
	}
	chunk := result.ToChunks(nil)[chunkPos]
	if chunk == nil {
		host.Out().Warning.Printfln("没有收到区块 %s", chunkPos)
		return
	}
	blockPos := frame.CubePos{
		int(math.Floor(float64(position.X()))),
		int(math.Floor(float64(position.Y()))),
		int(math.Floor(float64(position.Z()))),
	}
	runtimeID, nbt := chunk.GetBlockWithNbt(blockPos)
	host.Out().Info.Printfln("区块 %s 的方块 %s: runtime ID=%d, NBT=%v", chunkPos, blockPos, runtimeID, nbt)
}

func init() {
	objectentry.Register(func() frame.Component { return &component{} })
}
