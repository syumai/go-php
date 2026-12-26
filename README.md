# go-php

PHP 8.5.0 の C ソースを [php-wasm](https://github.com/syumai/php-wasm/tree/50f56a4449f45f02bef1ed5007f2fb7329278e8c) で
WASI 向けにビルドし、[wasm2go](https://github.com/goccy/wasm2go/tree/v0.9.1)
で変換した Go ライブラリと CLI です。Go 1.25 以降で利用できます。
生成コードと初期メモリデータを同梱しています。外部 Go モジュール、
PHP、Wasm ランタイム、Node.js、cgo のインストールは不要です。

```sh
echo '<?php echo PHP_VERSION, " ", 6 * 7;' | CGO_ENABLED=0 go run ./cmd/go-php
# 8.5.0 42
go run ./cmd/go-php -timeout 2s example.php
```

## Go API

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    php "github.com/syumai/go-php"
)

func main() {
    ctx := context.Background()
    rt, err := php.New(ctx)
    if err != nil { log.Fatal(err) }
    defer rt.Close(ctx)

    runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
    defer cancel()
    result, err := rt.Run(runCtx, "合計 <?= array_sum([10, 20, 12]) ?>")
    if err != nil { log.Print(err); return }
    if result.Status != 0 { log.Print(result.Stderr); return }
    fmt.Println(result.Stdout)
}
```

- Run ごとに新しい PHP インスタンスを作り、実行後に線形メモリを解放します。
  同じ Runtime で並行実行できます。Close は実行中のリクエストに中断を通知します。
- PHP 開始タグを含む文字列を渡してください。ソースは最大 16 MiB で NUL を含められません。
  標準出力はバイナリを含められます。標準出力と診断の合計が 8 MiB を超えると
  ErrOutputLimit を返します。各インスタンスの線形メモリ上限は 256 MiB です。
- 構文エラーや例外は Result.Status と Stderr を確認してください。
  Status は埋め込み API の結果です。exit(n) の n は保持しません。
  タイムアウトや実行障害は Go の error です。CLI の既定の実行時間は 5 秒です。
- 空の WASIConfig を使い、ホストのファイルや環境変数は渡しません。
  Fiber、OPcache、動的拡張、ネットワーク、子プロセスには対応しません。
  実験用の固定バージョンです。信頼できないコードを安全に実行できるかは未検証です。

## 生成と検証

[goccy/go-python](https://github.com/goccy/go-python) を参考に、
internal/request.go がリクエストごとに Wasmify の Module を構築します。
生成されたサービスのメソッド 0 を呼び、context のキャンセルを
wasm2go の Interrupt に接続します。internal/php.go と
internal/internal/wasm2go/ は生成物です。data.bin は初期メモリの内容です。

```sh
make test                     # CGO_ENABLED=0 で全パッケージをテスト
make vet                      # 手書きコードと生成コードを分けて確認
go test -race .               # 並行実行と中断を検証
make generate                 # 隣の php-wasm の WASI 版から Go コードを再生成
make -C ../php-wasm go        # PHP の C ソースから再ビルドする場合
make sync                     # 上で生成されたコードと Wasm の SHA-256 を反映
(cd ../php-wasm && shasum -a 256 -c ../go-php/php-wasi.sha256)
```

wasm2go が生成する goto を含むコードには go vet の unreachable 診断が出ます。
make vet は生成された wasm2go パッケージだけこの診断を無効化します。

This product includes PHP software, freely available from https://www.php.net/.
See LICENSE.php, LICENSE.wasmify and LICENSE.wasm2go.
