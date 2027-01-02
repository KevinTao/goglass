# <img src="docs/logo.svg" width="48" height="48" align="absmiddle" alt=""> goglass

[![Go Reference](https://pkg.go.dev/badge/github.com/kevintao/goglass.svg)](https://pkg.go.dev/github.com/kevintao/goglass)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | [简体中文](README.zh-CN.md) | **日本語**

**[mygo](https://github.com/egoist/mygo) ネイティブデスクトップアプリ向けの Solid Glass & Liquid Glass UI コンポーネントライブラリ。**

`goglass` は、[solid-glass](https://deeplethe.github.io/solid-glass) の質感と Apple スタイルの Liquid Glass 光学屈折を純粋な Go ネイティブ UI にもたらします。**HTML・JavaScript・WebView は一切不要**で、MyGo の GPU ネイティブ描画上で 57 種類のコンポーネント、ライト/ダークのデザイントークン、リアルタイム屈折マテリアル、スプリング物理インタラクションを提供します。

| ライト (Light) | ダーク (Dark) |
| --- | --- |
| ![Light](docs/light.jpg) | ![Dark](docs/dark.jpg) |

| Liquid（グラスプラグイン） | Lens（Liquid Glass 光学屈折） |
| --- | --- |
| ![Liquid](docs/liquid.jpg) | ![Lens](docs/lens.jpg) |

### インタラクティブモーション & Liquid Glass 物理

| Slider（レンズ拡大ノブのドラッグ & ツールチップ） | Tabs（スプリング滑走 & 連動） |
| --- | --- |
| ![Slider Motion](docs/motion-slider.webp) | ![Tabs Motion](docs/motion-tabs.webp) |

| Buttons（ホバー2軸膨張 & 押下バウンス） | Capsule（揺らぐ液体ウェーブ & メニスカス光） |
| --- | --- |
| ![Buttons Motion](docs/motion-buttons.webp) | ![Capsule Motion](docs/motion-capsule.webp) |

---

## 主な特徴

- **57 種類のネイティブコンポーネント** — フォーム、ボタン、カード、オーバーレイ、ナビゲーション、テーブル、チャート、ゲージ、リキッドカプセルメーター、タイムバーまで網羅。
- **3 つの統一グラススタイル** — すべてのコンポーネントで切り替え可能：
  - **Solid（デフォルト）**：上端のスペキュラライン、ヘアライン枠線、柔らかな影を備えたスモークガラスパネル。
  - **Liquid**：`mygo/plugins/glass` によるリアルタイム背景すりガラス表現。
  - **Lens**：`goglass/liquid` によるリアルタイムエッジ屈折、連続スーパー楕円（Squircle）コーナー、スペキュラハイライト。
  - **カスタム（`LiquidWith`）**：任意の `ui.Material` を注入可能。
- **心地よいスプリング物理アニメーション** — 押下時の拡大、ドラッグ追従とソフトボディ変形、ポインター追従グロウ、スプリング駆動のスライダー/タブ/針、揺らぐ液体ウェーブ。
- **アクセシビリティとシステム設定対応** — ライト/ダーク自動追従、スクリーンリーダー向けロール/レンジ/ラベル、キーボード操作、および `ReduceMotion` / `ReduceTransparency` に完全対応。

---

## インストール

**Go 1.27.4+** と [mygo v1.0.0-beta.16](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.16) が必要です。

```bash
go get github.com/kevintao/goglass
```

---

## クイックスタート

MyGo のネイティブ Go DSL を使います。引数のない関数を `ui.View` に渡すと、マウント時に一度だけビューが構築されます。移行時はコンストラクターのコンテキスト引数を削除し、可変状態は `ui.Signal` で渡します。レイアウトは `Element.Style` で指定し、イベントのコールバックで状態を更新します。

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/theme"
)

func view() {
	email := ui.NewSignal("")
	saved := ui.NewSignal("")
	t := theme.Resolve(ui.Current())
	ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Background(t.Background), style.Padding(24),
		style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		card.New(
			card.Title("Contact"),
			card.Content(func() {
				input.New(email, input.Name("Email"),
					input.Placeholder("you@example.com"),
					input.Clearable(true)).Style(style.Width(260))
				ui.Text(saved)
			}),
			card.Footer(func() {
				ui.Spacer()
				button.New("Save", button.Primary,
					button.Disabled(func() bool { return email.Get() == "" }),
				).OnClick(func() { saved.Set("Saved " + email.Get()) })
			}),
		).Style(style.Width(320))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "goglass",
			Width: 640, Height: 420,
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

---

## インタラクティブ Gallery サンプル

[`examples/gallery`](examples/gallery) に全 57 コンポーネントを一覧できるデモアプリを収録しています：

```bash
go run ./examples/gallery
```

主な起動オプション：

```bash
# スキン・背景・表示ページを指定して起動
go run ./examples/gallery -skin lens -backdrop photo -page "Capsule"
go run ./examples/gallery -skin lens -backdrop mesh -page Picker
go run ./examples/gallery -skin lens -backdrop mesh -page "Tag Bar"
go run ./examples/gallery -skin lens -backdrop mesh -page "Vertical Text"
go run ./examples/gallery -skin lens -backdrop mesh -page Typography
go run ./examples/gallery -skin lens -backdrop mesh -page Filmstrip
go run ./examples/gallery -skin lens -backdrop mesh -page Transitions
go run ./examples/gallery -skin lens -backdrop mesh -page "Photo Gallery"
go run ./examples/gallery -skin lens -backdrop mesh -page "Date Picker"
go run ./examples/gallery -skin liquid -backdrop prism -page "Gauge"

# 任意の画像を背景に使用
go run ./examples/gallery -photo /path/to/wallpaper.jpg

# ウィンドウを開かずにスナップショット画像を書き出し
go run ./examples/gallery -shot ./out
```

| スライダー & プログレス | ゲージ & タイムバー |
| --- | --- |
| ![Sliders](docs/sliders.jpg) | ![Gauge](docs/gauge-lens.jpg) |

| ドック式タブバー | サイドバー |
| --- | --- |
| ![Tabs](docs/tabs-docked.jpg) | ![Sidebar](docs/sidebar-lens.jpg) |

---

## コンポーネントスクリーンショット

### コントロール & サーフェス

| ボタン (Button) | カード (Card) |
| --- | --- |
| ![Buttons](docs/buttons.jpg) | ![Cards](docs/cards.jpg) |

| 丸型ガラスボタン (Round Buttons) | ドロップダウン (Dropdown / Select) |
| --- | --- |
| ![Round Buttons](docs/rounds.jpg) | ![Selects](docs/selects.jpg) |

### プログレス・カプセル・スライダー

| カプセルメーター (Light) | カプセルメーター (Dark) |
| --- | --- |
| ![Capsule](docs/capsule.jpg) | ![Capsule Dark](docs/capsule-dark.jpg) |

| プログレスバー (Progress) | スライダー押下時 (Slider Pressed) |
| --- | --- |
| ![Progress](docs/progress.jpg) | ![Sliders Pressed](docs/sliders-pressed.jpg) |

### ナビゲーション & レイアウト

| セグメントコントロール (Segmented) | モジュールナビゲーター (Navigator) |
| --- | --- |
| ![Segmented](docs/segmented.jpg) | ![Modules](docs/modules-stacked.jpg) |

| タイムバー (Timebar) | プリズム背景 (Prism Backdrop) |
| --- | --- |
| ![Timebar](docs/timebar.jpg) | ![Prism](docs/prism.jpg) |

| 折りたたんだタグバー | 展開したタグパネル |
| --- | --- |
| ![Tag Bar](docs/tagbar.jpg) | ![Tag Bar Open](docs/tagbar-open.jpg) |

| Vertical Text | Empty |
| --- | --- |
| ![Vertical Text](docs/verticaltext.jpg) | ![Empty](docs/empty-illustration.jpg) |

| Time bar | Photo Card |
| --- | --- |
| ![Time bar](docs/timebar-seasons.jpg) | ![Photo Card](docs/photocard-favorites.jpg) |

[アルバムのサンプルと API（中国語）](docs/photo-components.zh-CN.md)

| Typography | Filmstrip | Transitions |
| --- | --- | --- |
| ![Typography](docs/typography.jpg) | ![Filmstrip](docs/filmstrip-chapters.jpg) | ![Transitions](docs/transitions.jpg) |

[文字スタイル、章の区切りと画面遷移（中国語）](docs/album-tools.zh-CN.md)

| フォトギャラリー | グループ別パレット | 日付ごとの情報 |
| --- | --- | --- |
| ![Photo Gallery](docs/photo-gallery.jpg) | ![Picker](docs/picker-grid.jpg) | ![Date Picker](docs/datepicker-meta.jpg) |

[写真・配色・日付の使用例、キーボード操作と性能測定（中国語）](docs/photo-library.zh-CN.md)

### チャート & データテーブル

| ラインチャート (Line Chart) | バーチャート (Bar Chart) |
| --- | --- |
| ![Line Chart](docs/linechart.jpg) | ![Bar Chart](docs/barchart.jpg) |

| パイ / ドーナツ / ローズチャート (Pie Chart) | データテーブル (Table) |
| --- | --- |
| ![Pie Chart](docs/piechart.jpg) | ![Table](docs/table.jpg) |

---

## コンポーネント一覧

すべての UI コンポーネントは `github.com/kevintao/goglass/components/<name>` に配置され、統一された `Option`、`Size`、`Solid`/`Liquid`/`Lens`/`LiquidWith` API と `ui.Element` 埋め込みを備えています。

### 基本操作・レイアウト
| パッケージ | 説明 |
| --- | --- |
| `components/button` | 7 バリアント、8 サイズ、丸型アイコンボタン、ローディング、押下拡大・ドラッグ追従 |
| `components/glasspair` | ガラスの縁を共有する一対のアクションボタン |
| `components/toolbar` | キーボード操作、アクセシブルな名前、ネイティブのオーバーフローメニューに対応するツールバー |
| `components/card` | ヘッダー・説明・アクション・本文・フッター構成のガラスカード |
| `components/separator` | 水平・ラベル付き・垂直のヘアライン区切り線 |

### フォーム・入力
| パッケージ | 説明 |
| --- | --- |
| `components/form` | ラベル、説明、エラーを関連付け、最初の無効な項目にフォーカスできるレスポンシブフォーム |
| `components/input` | アイコン、クリアボタン、パスワード切替、バリデーション対応のテキスト入力 |
| `components/textarea` | 行数指定・文字数カウンター・バリデーション対応の複数行入力 |
| `components/checkbox` | 不確定状態（indeterminate）・説明文・カスタム色対応チェックボックス |
| `components/radio` | 縦横レイアウト・アニメーション対応ラジオボタングループ |
| `components/choicecard` | 行のハイライトをドラッグして選択できる単一選択カード。選択肢の更新にも対応 |
| `components/toggle` | スプリングアニメーション付きガラストグルスイッチ |
| `components/slider` | ドラッグ時に変形・発光するノブ、目盛り、ツールチップ付きスライダー |
| `components/stepper` | ガラスでつながるステッパー。上下限、小数刻み、ボタンと数値表示のカスタマイズに対応 |
| `components/dropdown` | 検索・グループ・区切り線・チェックマーク対応のガラスセレクト |
| `components/datepicker` | 上下限を含む日付範囲、キーボード操作、タイムゾーン指定に対応。日ごとに件数、ドット、読み上げ用の説明を追加可能 |
| `components/picker` | 星評価、ドラッグ式のカラータグ、独自の表示、色名と16進カラーコードを表示できるグループ別パレット |

### ナビゲーション・絞り込み
| パッケージ | 説明 |
| --- | --- |
| `components/tabs` | フローティングおよび上下ドック対応のスライド式タブバー |
| `components/segmented` | 非同期 Pending プレビュー・拒否シェイク付き 2〜4 項目セグメントコントロール |
| `components/sidebar` | セクション・バッジ・サブメニュー・折りたたみ対応サイドバー |
| `components/navigator` | スプリング幅アニメーションで切り替えるデッキ型モジュールナビゲーター |
| `components/breadcrumb` | アイコン・カスタム区切り対応のパンくずリスト |
| `components/pagination` | 自動省略記号付きページネーションバー |
| `components/command` | ライブ検索・グループ・ショートカット表示付き `⌘K` コマンドパレット |
| `components/tagbar` | 検索、折り返し表示、複数選択、タグ管理に対応したフローティングタグバー |
| `components/steps` | 発光ダブルリング・光沢コネクター・追従ガラスコールアウトカード付きマルチステップインジケーター |

### オーバーレイ・メニュー
| パッケージ | 説明 |
| --- | --- |
| `components/dialog` | モーダルおよび確認アラート用ガラスダイアログ |
| `components/drawer` | 左右エッジからスライド表示するガラスドロワー |
| `components/popover` | 任意の要素にアンカー配置できるフローティングポップオーバー |
| `components/popup` | トリガーから液体のように形を変えて開き、閉じるとトリガーに溶け込む Liquid Glass ポップアップ |
| `components/bubble` | 要素またはウィンドウ座標を指す吹き出し。フッターをカスタマイズ可能 |
| `components/menu` | ボタンから開くメニュー。アイコン、ショートカット表示、チェック項目、グループ、破壊的操作に対応 |
| `components/contextmenu` | 右クリックまたはウィンドウ座標から開くコンテキストメニュー。サブメニューに対応 |

### 表示・フィードバック
| パッケージ | 説明 |
| --- | --- |
| `components/accordion` | 単一/複数展開対応の折りたたみガラスパネル |
| `components/alert` | アクション・閉じるボタン付きインラインコールアウト |
| `components/toast` | 自動消去オーバーレイ通知スタックおよびインラインバナー |
| `components/badge` | ステータスドット・削除ボタン付きセマンティックバッジ |
| `components/avatar` | 画像/イニシャルアバター、プレゼンスドット、重ね表示グループ |
| `components/skeleton` | シマー光沢アニメーション付きスケルトンローダー |
| `components/empty` | 幅に合わせたイラストまたはアイコン、個別に装飾できる見出しと説明、操作ボタン |
| `components/progress` | 確定進捗（スプリング補間）および不確定スライドプログレスバー |

### データ・可視化
| パッケージ | 説明 |
| --- | --- |
| `components/table` | ソート・行選択・固定行高の仮想表示・ストライプ・コンパクト表示対応データテーブル |
| `components/listbox` | レスポンシブ複数列・ライブ絞り込み・仮想スクロール対応の高密度選択グリッド |
| `components/linechart` | スムーズ/折れ線/階段状のライン & エリアチャート |
| `components/barchart` | グループ・積み上げ・100% 積み上げ・横向きガラス棒グラフ |
| `components/piechart` | 円グラフ・ドーナツ・ローズチャート（スプリング展開・滑らかな変形） |
| `components/gauge` | ゾーン色分け・レッドライン・スプリング針・ドラッグ/キーボード操作対応ゲージ |
| `components/capsule` | 揺らぐ単層ウェーブ・ホバー/押下拡大/ドラッグ変形・自動配色対応のカプセルメーター |
| `components/route` | フロー光アニメーション・レスポンシブ方向切替・中間ホップ折りたたみ対応の汎用ルート／チェーン可視化コンポーネント |

### メディア・写真ライブラリ
| パッケージ | 説明 |
| --- | --- |
| `components/photocard` | 組み立て可能な暗室マイクロガラス写真カード（`Frame`・`Viewport`・`Info`）。状態連動の多重オーバーレイ（`Layer`/`OverlaySlot`）、カスタム `Media`/`Bottom` スロット、スキン継承の `Scrim`・`Pill`・`IconButton` に対応 |
| `components/filmstrip` | 2,400 枚以上の写真を仮想化。直線・曲線表示、矢印、ドラッグ用レンズ、章の区切り、表示中の写真へのマークに対応 |
| `components/gallery` | 高さを揃えた可変幅の写真を仮想化して横に表示。中央へのスナップ、右から左の表示、フィルムストリップとの連動に対応 |
| `components/timebar` | 画面端の日付スクラバー。すりガラスの日付表示、ID ごとの目盛りのスタイル、ドラッグスクロール、自動非表示に対応 |

### アイコン・文字
| パッケージ | 説明 |
| --- | --- |
| `components/sfsymbol` | テーマ色と代替 SVG に対応した Apple のネイティブシンボル |
| `components/pulsoicon` | `mygo-pulsoicon` による 10,380 種のマイクロアニメーション付きベクターアイコン（Outline/Solid・`Within` 連動・リアクティブオプション対応） |
| `components/verticaltext` | 書記素単位の省略、英数字のペア表示、読み上げ用の名前に対応した縦書きラベル |

### ドメインプリセット
| パッケージ | 説明 |
| --- | --- |
| `components/diagnostics` | 公開 IP、所在地、サイト検査、再検査、詳細を個別に配置できるビュー |
| `components/sitecheck` | サイトの検査結果を表示する二段タイル。ガラス面、状態ドット、結果テキストを個別に組み合わせ可能 |

### コア基盤
| パッケージ | 説明 |
| --- | --- |
| `theme` | ライト/ダークのデザイントークン（`theme.Light()`、`theme.Dark()`、`theme.Resolve(c)`）およびスキン/サーフェス/ハイライト設定 |
| `liquid` | 再利用可能な Liquid Glass 光学 `ui.Material`（屈折・ベゼル・スペキュラ・透かし・Squircle） |
| `motion` | スプリング・時間プリセット、中断可能なドライバー、および `motion/fx` アニメーションプリミティブ |
| `transition` | 同じウィンドウ内で反転できる画面遷移、共有写真、フォーカス移動、視差効果の軽減に対応 |
| `feedback` | インタラクションフィードバック強度ポリシーとコンテキスト伝播（`Off`/`Subtle`/`Balanced`/`Full`） |
| `curve` | 連続角丸とイージングカーブのユーティリティ |
| `typography` | 9 種類の文字スタイル。テーマ別の指定と要素ごとの上書きに対応 |
| `icon` | SVG、SF Symbols、PulsoIcon アニメーションを統一的に扱うアイコン記述子 |

---

## Picker のカスタム表示

[Flat と Glass](docs/picker.jpg) は同じ操作に対応します。`variant.Set(picker.Glass)` で表示を切り替えられます。`Item.Active()` はホバー中やドラッグ中のプレビューを含み、`Item.Selected()` は確定した選択を示します。

`Item.Highlight()` は色やアイコンの切り替えに使える 0 から 1 の連続値です。星評価では選んだ星までが強調され、最後の星だけに丸い背景が付きます。

```go
variant := ui.NewSignal(picker.Flat)
picker.Rating(ui.NewSignal(4), 5, picker.Variant(variant))
picker.ColorTag(ui.NewSignal(4), nil, picker.Variant(variant), picker.Clearable(true))
picker.New(ui.NewSignal(1), []string{"S", "M", "L"}, picker.Variant(variant),
    picker.Content(func(item picker.Item) {
        ui.Text(item.Label).Style(style.Opacity(func() float32 {
            return .55 + .45*item.Highlight()
        }))
    }))
```

`Rating` は 1 から始まり、解除すると 0 になります。`ColorTag` と `New` は 0 始まりで、解除すると -1 になります。`Clearable(true)` を指定すると再クリックで選択を解除できます。[Gallery の例](examples/gallery/picker.go) と[ダーク表示](docs/picker-dark.jpg)もご覧ください。

## フローティングタグバー

タグバーの高さは 52 DIP の 1 行分です。**All tags** を開いて検索やスクロールをしても、下のコンテンツは動きません。**Combine** で複数選択し、**Apply** で確定します。`selection.Get().Any` が真ならいずれかのタグ、偽ならすべての選択タグに一致する項目を表示します。

```go
selection := tagbar.NewSelection("mist")
tagbar.New(selection, []tagbar.Item{
    {ID: "mist", Name: "Mist", Group: "Light", Count: 4},
    {ID: "dunes", Name: "Dunes", Group: "Places", Count: 3},
}, tagbar.Lens(true), tagbar.Rows(4))
```

リストのシグナルと `tagbar.Management` を渡すと、タグを編集できます。コールバック内でリストを同期的に更新します。`Merge` は残す ID と削除する ID のリストを受け取ります。`UnionCount` はプレビュー用に重複を除いた件数を返します。[Gallery のサンプル](examples/gallery/tagbar_page.go) では写真へのタグ付けと取り消しも試せます。

---

## グラススタイルの切り替え

```go
// Solid（デフォルト）
button.New("Save", button.Primary)

// Liquid（mygo グラスプラグイン）
button.New("Save", button.Primary, button.Liquid(true))

// Lens（goglass Liquid Glass 光学屈折）
button.New("Save", button.Primary, button.Lens(true))

// カスタムマテリアル
capsule.New(0.83, capsule.LiquidWith(func(t theme.Theme) ui.Material {
	return liquid.Material{
		Style:      liquid.Clear,
		Refraction: 16,
		Bezel:      11,
		Specular:   true,
	}
}))
```

### ガラスの透かし

Gallery の **Experiments → Glass Etching** で模様を試せます。マスクには `*ui.Bitmap` を再利用します。既定ではアルファ値が高さを表します。不透明なグレースケール画像には `UseLuminance: true` を指定します。

```go
card.New(card.Lens(true), card.Etching(&liquid.Etching{
    Mask: mask, Mode: liquid.EtchingEtched,
    Placement: liquid.EtchingBottom, Opacity: 0.08,
    FollowLight: true,
}), card.Title("Album"))
```

この例は陰刻です。平面の透かしには `EtchingWatermark`、浮き彫りには `EtchingEmbossed` を使います。`card.LiquidWithFunc` でシグナルを読むと、カードの内容を維持したまま `liquid.Material` を更新できます。高コントラスト、透明度の低減、高速ソフトウェア描画ではマスクを省略します。ソフトウェアでの撮影には `SoftwareLens: true` を指定します。

### ガラス面の共有

[Gallery](docs/surface-gallery.png) 右上のスキン選択の下にある **Surface** で切り替えます。**Auto** はガラスのコンテナ内で組み込みの表面を Flat にします。**Flat** はカスタム素材を含め、その面の背景サンプリングを止めます。**Glass** はガラスの内側でも選択したスキンを使います。選択時のハイライトは個別に設定できます。

`theme.WithSurface` で既定値を共有し、各コンポーネントの明示的な指定を優先します。下の例では Glass に切り替えると「保存」は Lens に戻り、「キャンセル」は Flat のままです。

```go
mode := ui.NewSignal(theme.SurfaceAuto)
ui.Themed(theme.WithSurface(theme.Light().UI(), mode.Get)).Children(func() {
    card.New(card.Lens(true), card.Content(func() {
        button.New("保存", button.Secondary, button.Lens(true))
        button.New("キャンセル", button.Surface(theme.SurfaceFlat))
    }))
})
```

### Tabs と Segmented の選択表示

`tabs.Highlight(tabs.Flat)` または `segmented.Highlight(segmented.Glass)` で静止時の選択表示を指定できます。外枠と押下時の動きはスキンに従います。どちらも `"flat"`、`"glass"`、共有シグナルを受け付けます。内蔵ガラススキンの既定値は Flat です。省略すると Solid と独自の `LiquidWith` は従来の表示を維持します。

```go
mode := ui.NewSignal(tabs.Flat)
page, period := ui.NewSignal(0), ui.NewSignal(0)

tabs.New(page, tabs.Labels("Inbox", "Sent"), tabs.Lens(true), tabs.Highlight(mode))
segmented.New(period, segmented.Labels("Day", "Week"), segmented.Highlight(mode),
	segmented.OnSelect(period.Set))

button.New("Glass").OnClick(func() { mode.Set(tabs.Glass) })
button.New("Flat").OnClick(func() { mode.Set(tabs.Flat) })
```

### Sidebar、Pagination、Table の選択表示

[Sidebar](docs/sidebar-lens.jpg)、[Pagination](docs/pagination.jpg)、[Table](docs/table.jpg) でも同じシグナルを共有できます。それぞれ `sidebar.Highlight(mode)`、`pagination.Highlight(mode)`、`table.Highlight(mode)` を指定します。Liquid と Lens の既定値は Flat です。省略時は Solid と `LiquidWith` の表示を維持します。Flat の選択行には `Row.Tint` またはテーマのアクセント色を使い、並べ替えのドラッグ中だけ行のレンズが浮き上がります。

### Slider と Toggle のつまみ

[Slider](docs/sliders.jpg) と [Toggle](docs/switches-dark.jpg) でも同じシグナル、定数、文字列 `"flat"` と `"glass"` を使えます。Liquid と Lens の既定値は Flat です。スライダーのつまみは進捗の色に合わせ、スイッチは白いつまみとトラックの色で状態を示します。`Highlight` を省略すると Solid と独自の `LiquidWith` の表示を維持します。

押下時に浮き上がるハイライトには[共通の非球面レンズ](docs/lens-components-light.png)を使います。光学距離は 3.0 DIP、中央の倍率は 0.96 倍で、輪郭に沿って柔らかい影が付きます。Tabs と Segmented のハイライトは各項目の幅に合わせて上下左右に同じだけ広がります。つまみや[ナビゲーション、並べ替え中の行](docs/lens-navigation-light.png)はそれぞれの形状を保ちます。

```go
mode := ui.NewSignal(theme.HighlightFlat)
level, enabled := ui.NewSignal(0.6), ui.NewSignal(true)

slider.New(level, 0, 1, slider.Lens(true), slider.Highlight(mode), slider.Label("Volume"))
toggle.New(enabled, toggle.Lens(true), toggle.Highlight(mode), toggle.Label("Audio"))

button.New("Glass").OnClick(func() { mode.Set(theme.HighlightGlass) })
button.New("Flat").OnClick(func() { mode.Set(theme.HighlightFlat) })
```

### ポップアップ、リスト、メーターのハイライト

Dropdown、Command、Progress、Capsule は `Highlight(mode)`、Listbox は `SelectionHighlight(mode)` を使います。同じ `theme.HighlightMode` シグナルを共有でき、Liquid と Lens の既定値は Flat です。`listbox.Highlight(false)` は組み込みのハイライトを非表示にします。

枠付きの棒グラフと計器は既定で外枠のガラスを共有します。個別に屈折を描画するには `barchart.GlassBars(true)` または `gauge.GlassDetails(true)` を指定します。

---

## ディレクトリ構成

```text
goglass/
├── components/         # 57 種類のネイティブ UI コンポーネント
├── examples/
│   └── gallery/        # 全コンポーネント収録のインタラクティブギャラリー
├── theme/              # ライト & ダーク デザイントークン
├── liquid/             # Liquid Glass 光学 ui.Material
├── internal/           # 共通描画・物理演算ヘルパー (chart, corner, face, follow, glow, motion)
├── docs/               # スクリーンショットと設計資料
├── doc.go
├── CONTRIBUTING.md
├── LICENSE
├── README.md
├── README.zh-CN.md
└── README.ja.md
```

---

## パフォーマンスとベストプラクティス

iOS Liquid Glass に倣ったレイヤー分離、マテリアル別 GPU コスト階層（`Solid` / `Liquid` / `Lens`）、仮想スクロールとゼロブラー高速モードの運用指針は [GPU 描画・グラスパフォーマンスガイド](docs/glass-performance-guide.ja.md) を参照してください。

---

## テスト実行

```bash
go test ./...
go vet ./...
```

---

## コントリビューション

Issue や Pull Request を歓迎します。提出前に [CONTRIBUTING.md](CONTRIBUTING.md) をご確認ください。

## 謝辞

- [mygo](https://github.com/egoist/mygo) — ネイティブ GPU アクセラレーション対応 Go UI フレームワーク
- [solid-glass](https://deeplethe.github.io/solid-glass) — Solid Glass デザインシステムの着想元
- [Glass-HQ/liquid-glass](https://github.com/Glass-HQ/liquid-glass) — 連続 Squircle 屈折とスペキュラの参考実装

## ライセンス

[MIT License](LICENSE) の下で公開されています。
