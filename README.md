# Obtidyinguo

ipadで作成したobsidianのドキュメントを整理するcli

**before**

```bash
.
├── documentA.md
├── documentB.md
├── documentC.md
├── image1.jpg
├── image2.jpg
└── image3.jpg
```

**after**
```
.
├── documentA.md
├── documentB.md
├── documentC.md
└── image
    ├── image1.jpg
    ├── image2.jpg
    └── image3.jpg
```

## 使い方

```bash
obtidyingup input_dir output_dir
```

## 仕様

- リンクの形式はwiki記法マークダウン記法問わずマークダウン記法に変換
- 画像は圧縮される
- コピーや圧縮完了のログを出力する

## 言語仕様

go 1.23 標準パッケージのみで実装
