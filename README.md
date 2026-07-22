# go-peersub

[pion/webrtc](https://github.com/pion/webrtc) を使った WebRTC ベースの P2P pub/sub ライブラリ。シグナリングサーバーで初回接続を仲介した後、トピックごとにピア間でメッセージをフラッディング配信する。

## Features

- `peersub.NewClient(roomId)` でクライアントを生成し、`Publish(topic, data)` / `Subscribe(topic, handler)` でトピック単位の pub/sub を実現
- シグナリングは WebSocket(既定 `wss://rtc.tik-choco.com/signaling`)経由。切断時は指数バックオフで自動再接続し、既存ルームへ再参加
- メッセージはフラッディング方式で伝播(`pkg/peersub/flooding.go`)、既知メッセージのキャッシュにより重複配信・ループを抑制(`CacheExpiry` で自動クリーンアップ)
- ルームごとに WebRTC DataChannel(`peersub` ラベル)を張り、ID の大小比較で接続を一意に開始する仕組み

## Usage

```bash
go get github.com/tik-choco-lab/go-peersub

go run ./cmd/example <room-id>
# > sub chat
# > pub chat hello
```

```go
client, err := peersub.NewClient("my-room")
defer client.Close()

client.Subscribe("chat", func(data []byte) { fmt.Println(string(data)) })
client.Publish("chat", []byte("hello"))
```

## Requirements

- Go 1.22 以上
- シグナリングサーバー(既定で tik-choco 内部の `wss://rtc.tik-choco.com/signaling` に接続する)
