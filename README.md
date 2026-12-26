# go-php

PHP 8.5.0 の C ソースを [php-wasm](https://github.com/syumai/php-wasm/tree/4203ed9d00d31a0e6204365ac4d76c3d8fa16cb4) で
WASI 向けにビルドし、[wasm2go](https://github.com/goccy/wasm2go/tree/v0.9.1)
で変換した Go ライブラリと CLI です。Go 1.25 以降で利用できます。
生成コードと初期メモリデータを同梱しています。外部 Go モジュール、
PHP、Wasm ランタイム、Node.js、cgo のインストールは不要です。

```sh
make build  # 配布用の bin/go-php を作成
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

## ビルドの選択

通常の開発には Go 1.27.5 と `go build ./cmd/go-php` を推奨します。
`make build` は cgo を無効にし、デバッグ情報とシンボルテーブルを除いた CLI を出力します。
Go 1.25 系では p4 の最適化に数分かかる場合があるため、
`make build` と `make test` はそのパッケージにだけ `-N -l` を渡します。

[wasm2go のアセンブリ生成](https://github.com/goccy/wasm2go/blob/v0.9.1/docs/large-modules.md)
を使い、amd64 と arm64 では特に大きな関数を含む 8 パッケージにアセンブリを同梱しています。
小さな関数が多いパッケージと他の CPU は Go 実装を使います。
38 個の生成パッケージを 6 系列に分けて並列コンパイルします。
ビルド時のメモリを抑えたい場合は `go build -p 2 ./cmd/go-php` を使えます。

## CLI の計測結果

Apple M2 Pro（12 コア、16 GiB）、macOS arm64、Go 1.27.5、CGO_ENABLED=0。
改善前の [8ef0e87](https://github.com/syumai/go-php/tree/8ef0e8708cebca6f9663c80a50e36cd02ff19fe5)
と、php-wasm 4203ed9 の生成物を使用した版を交互に 3 回ずつ測定しました。

| 指標 | 改善前 | 改善後 |
| --- | ---: | ---: |
| 空の GOCACHE からのビルド（中央値） | 18.882 秒 | 5.930 秒 |
| 変更なしの再ビルド（中央値） | 0.101 秒 | 0.071 秒 |
| 通常ビルド | 28,395,762 B | 24,839,874 B |
| 両方とも -ldflags="-s -w" を指定 | 18,808,578 B | 16,401,634 B |

`go build -buildvcs=false -o … ./cmd/go-php` を実行し、
標準ライブラリも含むビルド時間を測りました。各試行で一時キャッシュを新設します。
PHP の C ビルドと Go コード生成は含みません。2 つの作業ツリーを比較するには
`python3 scripts/bench-build.py ../go-php-before .` を実行してください。

初期データ展開を含む CLI の起動から終了までの時間も測りました。
配布用バイナリに `<?= 42 ?>` を標準入力から渡し、各 30 回の中央値が
5.48 ms から 15.32 ms になりました。Go API ではこの展開はプロセスごとに一度です。

## 生成と検証

[goccy/go-python](https://github.com/goccy/go-python) を参考に、
internal/request.go がリクエストごとに Wasmify の Module を構築します。
生成されたサービスのメソッド 0 を呼び、context のキャンセルを
wasm2go の Interrupt に接続します。internal/php.go と
internal/internal/wasm2go/ は生成物です。data.bin.gz は初期メモリの圧縮データです。
初回の Run で一度だけ展開し、各実行用のメモリにコピーします。

```sh
make test                     # CGO_ENABLED=0 で全パッケージをテスト
make vet                      # 手書きコードと生成コードを分けて確認
go test -race .               # 並行実行と中断を検証
make bench-build              # 空のビルドキャッシュで 3 回計測（Python 3）
make generate                 # 隣の php-wasm の WASI 版から Go コードを再生成
make -C ../php-wasm go        # PHP の C ソースから再ビルドする場合
make sync                     # 上で生成されたコードと Wasm の SHA-256 を反映
(cd ../php-wasm && shasum -a 256 -c ../go-php/php-wasi.sha256)
```

wasm2go が生成する goto を含むコードには go vet の unreachable 診断が出ます。
make vet は生成された wasm2go パッケージだけこの診断を無効化します。

This product includes PHP software, freely available from https://www.php.net/.
See LICENSE.php, LICENSE.wasmify and LICENSE.wasm2go.
