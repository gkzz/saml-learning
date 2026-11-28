# Step 1 — RSA 署名と X.509 証明書

署名を検証するときは、受け取ったバイト列と署名が公開鍵に対して正しいかを確かめます。認証結果を受け入れるには、その公開鍵が期待する IdP の鍵だと判断できる根拠も必要です。この二つを Go 標準ライブラリの小さなプログラムで確かめます。

## 1. 元のメッセージと変更後のメッセージを検証する

リポジトリのルートで実行します。Go はルートの `go.mod` に記載されたバージョン以上を使います。両方の実験で RSA 2048 ビットの鍵を実行時に生成し、メモリ内だけで扱います。

```sh
go run ./labs/01-rsa-signature
```

[検証コード](../labs/01-rsa-signature/main.go)では、`sha256.Sum256` が `user=alice` のバイト列から 32 バイトのダイジェストを求めます。`rsa.SignPKCS1v15` は秘密鍵とダイジェストから署名を生成し、`rsa.VerifyPKCS1v15` は公開鍵、ダイジェスト、署名を照合します。公開鍵は配布でき、秘密鍵の管理は署名側が担います。署名付きメッセージの内容は受信者が読めます。[Go の SHA-256 API](https://pkg.go.dev/crypto/sha256#Sum256)、[Go の RSA 署名 API](https://pkg.go.dev/crypto/rsa#SignPKCS1v15)

```mermaid
flowchart LR
    A["送信側のメッセージ"] --> B["SHA-256"]
    B --> C["秘密鍵で署名"]
    C --> D["署名"]
    E["受信したメッセージ"] --> F["受信側で SHA-256"]
    F --> H["署名を検証"]
    D --> H
    G["事前に信頼した公開鍵"] --> H
```

出力では二つのダイジェストを比較できます。元のメッセージは `accepted`、大文字を一文字含む `user=Alice` は `rejected` と表示されます。二つ目の文字列を元と同じ `user=alice` に変えて再実行すると、同じ署名が通り、プログラムは想定と違ったことをエラーで報告します。

## 2. 証明書を読み取ることと、信頼することを分ける

```sh
go run ./labs/02-x509-certificate
```

[検証コード](../labs/02-x509-certificate/main.go)では、`x509.CreateCertificate` で同じ鍵を使って自己署名証明書を作り、`x509.ParseCertificate` で DER バイト列から公開鍵と有効期間を含む証明書を読み取ります。`cert.Verify` にはローカルで用意した信頼ストアと検証時刻を渡します。[Go の X.509 API](https://pkg.go.dev/crypto/x509#Certificate.Verify)

| 条件 | 出力 | 判定の理由 |
| --- | --- | --- |
| 空の信頼ストアで検証 | `empty trust store: rejected` | 信頼の起点が見つからない |
| 自分で生成した証明書を信頼ストアに登録 | `configured trust anchor: accepted` | 同じ証明書が信頼の起点にあり、検証時刻が有効期間内 |
| 検証時刻を有効期限の 1 秒後に進める | `after expiration: rejected` | 検証時刻が有効期間外 |

この実験の信頼の根拠は、検証側が自分で生成した証明書を選んだことです。実際の IdP 連携では、管理者が確認済みの設定や、真正性を確認したメタデータから署名鍵を取得します。SAML Metadata 2.0 の §2.4.1.1 では、署名や暗号化に用いる鍵の情報を `KeyDescriptor` で表します。表の有効期限の挙動は、この実験で呼んだ Go の `x509.Verify` のものです。[OASIS SAML Metadata 2.0 §2.4.1.1](https://docs.oasis-open.org/security/saml/v2.0/saml-metadata-2.0-os.pdf#page=15)

## 理解の確認

1. 受信側が `user=Alice` のダイジェストを自分で計算すると、元の署名で検証が失敗するのはなぜですか。
2. 証明書を読み取れた時点と、信頼ストアに登録した後では、何を確認できていますか。
3. SP が IdP の認証結果を受け入れるとき、署名の検証に使う公開鍵は、どの情報を根拠に選びますか。
