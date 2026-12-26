# go-php

Go 1.25 以降で PHP 8.5.13-dev を実行する実験用ライブラリと CLI です。
PHP、Node.js、cgo は不要です。

```sh
echo '<?php echo 6 * 7;' | go run ./cmd/go-php
go run ./cmd/go-php -timeout 2s example.php
CGO_ENABLED=0 go test ./...
```

## Go から呼ぶ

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

New は Wasm をコンパイルするため初回に数秒かかります。同じ Runtime を再利用できます。
Run ごとに新しいインスタンスを作成し、並行実行時も PHP の変数や出力を共有しません。
PHP コードは開始タグを含む文字列で渡します。NUL を含むソースには対応していません。

- PHP の構文エラーや例外は Result.Status と Stderr を確認してください。
  Status は SAPI の戻り値で、exit(n) の n とは異なります。
- タイムアウトや Wasm の実行障害は Go の error で返します。
  CLI の既定の実行時間は 5 秒です。ライブラリは呼び出し側で期限を設定してください。
- インスタンスごとの線形メモリは初期 64 MiB、最大 256 MiB です。
  stdout と stderr の合計が 8 MiB を超えると ErrOutputLimit を返します。
- ホストのファイル、環境変数、ネットワーク、外部プロセスは公開しません。
  host.go は Emscripten の一部のみを実装しています。ファイル操作、ソケット、
  OS 依存の関数、拡張機能の動作は保証しません。信頼できないコードの隔離用途は未検証です。

## 実装と更新

[goccy/go-python](https://github.com/goccy/go-python) のランタイム分離と
[goccy/perl-wasm](https://github.com/goccy/perl-wasm) のビルド構成を参考にしました。
[php-wasm の固定版](https://github.com/syumai/php-wasm/tree/357096478634f218fe6332b6a91a71753ed30787)
で Wasmify により最適化した php.wasm を go:embed で取り込み、wazero で実行します。
Emscripten の関数テーブル呼び出しには wazero の experimental/table を使います。
Wasmify の wasm2go コード生成は使用していません。

更新時は隣にある php-wasm で make wasm と make test を実行し、
loader.mjs の関数名と引数が host.go と php.go に一致することを確認します。
その後、以下を実行してください。

```sh
cp ../php-wasm/php.wasm .
go test ./...
go vet ./...
```

PHP includes software from the PHP project, freely available from https://www.php.net/.
See LICENSE.php and LICENSE.playground.
