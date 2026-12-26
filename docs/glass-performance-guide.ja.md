# GoGlass GPU 描画・グラスパフォーマンスガイド

[English](glass-performance-guide.md) | [简体中文](glass-performance-guide.zh-CN.md) | **日本語**

リアルタイム背景ブラー（Backdrop Blur）、光学屈折（Optical Refraction）、スペキュラハイライトは追加のオフスクリーン GPU キャプチャとシェーダーパスを必要とします。`goglass` と `mygo` で構築するネイティブデスクトップアプリをあらゆる環境で安定して 60〜120 fps で動作させるため、本ガイドでは **Apple iOS / macOS Liquid Glass ヒューマンインターフェイスガイドライン（HIG）** のレイヤー設計原則と GoGlass の実際の GPU 描画パイプラインを組み合わせた最適な利用指針をまとめます。

---

## 1. 基本原則：iOS Liquid Glass に学ぶレイヤー分離

iOS の Liquid Glass が高い透明感と滑らかなフレームレートを両立できている理由は、**明確なレイヤー分離と節度ある適用**にあります。

1. **グラスは「ナビゲーション・フローティング操作層」に使い、「コンテンツ層」には使わない**
   - `Liquid` / `Lens` マテリアルは、コンテンツの上に浮かぶナビゲーションバー、タブバー、ツールバー、主要アクションボタン、一時的なオーバーレイに限定します。
   - コンテンツ層（リスト行、テーブルセル、長文、写真グリッド、高密度フォーム）は軽量なサーフェス（`Solid` またはブラーなしプリミティブ）に保ち、描画性能と可読性を最優先します。
2. **「グラスの上にグラス」を重ねない（No Glass on Glass）**
   - 背景サンプリングを行うグラスコンテナの中に、さらに `Liquid` / `Lens` コントロールをネストしないでください。
   - MyGo の GPU パイプラインでは、背景サンプリング層が増えるたびにオフスクリーンコピーとフル解像度のブラー／屈折パスが追加され、GPU フィルレート負荷が急増するとともに文字コントラストも低下します。
3. **連続アニメーションはフォーカス対象に絞る**
   - 常時動作するシェーダー演出（`LightSweep`、液体ウェーブ、ポインター追従グロウなど）は現在のフォーカスや重要ステータスに限定し、多数の静止要素で同時稼働させないでください。

---

## 2. GoGlass マテリアルの GPU 描画コスト階層

負荷の低い順に 5 段階へ分類しています。画面の役割に応じて適切な階層を選択してください。

| コスト階層 | マテリアル / 設定 | GPU 描画負荷の特性 | 推奨される用途 |
| --- | --- | --- | --- |
| **Tier 0（最小）** | 純粋な GPU プリミティブ / `Blur = 0, ControlBlur = 0` / `photocard.Solid(true)` | **背景サンプリングパス 0 回**。角丸塗りつぶしと枠線のみで大規模スクロール時も 120 fps 安全 | 長いリスト行、テーブルセル、写真グリッドカード、高密度バッジ、省電力モード |
| **Tier 1（低〜中）** | **Solid（デフォルト）** | `glass.Blur` とヘアライン。ブラーを使うカードと標準のオーバーレイでは、縁の反射を調整するために背景をもう一度読み取ります。GPU で描画するナビゲーションやスクロール領域の外枠も、ブラー有効時は同様です。小さなコントロールではベクター描画を使い、背景の追加読み取りを避けます。カードでは `card.LightNone` でこの処理を省略できます。 | 静的コンテンツカード（`card`）、フォーム入力、ダッシュボード枠、ダイアログ／ドロワー本体 |
| **Tier 2（中）** | **Liquid**（`mygo/plugins/glass`） | リアルタイム背景すりガラス + 環境輝度適応 + 押下スケール | フローティングナビゲーション（`sidebar`、`tabs`、`segmented`）、ツールバー、メニュー／ポップオーバー |
| **Tier 3（高）** | **Lens**（`goglass/liquid`） | 5 バンド色収差屈折 + 連続スーパー楕円ベゼル + スペキュラエッジ + スプリング押下変形 | 最上位フローティングバー、主要 CTA ボタン、フォーカス時の `popup` モーフ遷移、主役コントロール |
| **Tier 4（極高）** | 複数 `Lens` の重複 + 常時 `LightSweep` / `LightPointer` | 複数オフスクリーン取得 + 毎フレーム広範囲再描画。GPU 帯域を圧迫しやすい | **通常画面での同時多用は非推奨** |

---

## 3. UI レイヤー別の推奨スキン一覧

| UI レイヤー | 主なコンポーネント | 推奨スキン | 避けるべき使い方 |
| --- | --- | --- | --- |
| **フローティングナビ・操作バー** | `sidebar`、`tabs`、`segmented`、`toolbar`、`navigator`、`pagination` | **`Liquid`** または **`Lens`**（1 ウィンドウあたり 1〜2 本まで） | サイドバー内の各行ごとに個別の `Liquid`/`Lens` を設定する（バー側で一括適用する） |
| **一時オーバーレイ・フォーカス** | `dialog`、`drawer`、`popover`、`dropdown`、`menu`、`contextmenu`、`command`、`toast`、`popup` | **`Solid`** または **`Liquid`**。単一のモーフ `popup` には **`Lens`** 可 | `dialog`/`popover` 内のボタンや入力欄すべてを `Lens` にする |
| **スクロールリスト・グリッド** | `table`、`listbox`、`photocard` グリッド、`card` フィード | アイテム・カードは **Tier 0 / `Solid`**。外枠やスティッキーヘッダーのみ軽量グラス | スクロールリスト内の全行・全 `PhotoCard` に `Lens` や個別 `glass.Blur` を付与する |
| **フォーム・インライン部品** | `input`、`textarea`、`checkbox`、`radio`、`toggle`、`slider`、`stepper`、`badge`、`sitecheck` | デフォルトの **`Solid`**。主要 CTA（`button.Primary`）のみ任意で `Liquid`/`Lens` | 1 画面のフォーム内に 10 個以上の `Lens` コントロールを同時配置する |
| **チャート・ゲージ** | `barchart`、`linechart`、`piechart`、`gauge`、`capsule`、`timebar` | 外枠は **`Solid`**。主役となる 1〜2 個の指標のみ `Liquid`/`Lens` | 多数のチャートで常時 `LightSweep` アニメーションを同時実行する |

---

## 4. パフォーマンス最適化のための 6 つの実践ルール

### 1. 1 画面あたりのグラス数に上限を設ける
- **同時に表示される `Lens` サーフェスは 3〜4 個以内**を目安にします（例：フローティングナビ 1 + 主要 CTA 1 + アクティブなオーバーレイ 1）。
- **背景サンプリングを伴うサーフェス全体は 8〜12 個以内**に収め、それ以上の補助パネルは `Solid` またはブラーなしテーマへ下げてください。

### 2. 大規模リスト・写真グリッドは「仮想スクロール + ブラーなしカード」を徹底する
`listbox` で多数の要素を扱う場合は、`MaxHeight` による仮想スクロール、`listbox.Highlight(false)`、`photocard.Solid(true)` を組み合わせます（`Solid` の `PhotoCard` は本体・角丸バッジともに `glass.Blur` を使わず純粋な GPU 図形で描画され、`listbox` は `overscanForRow` により背の高いカードの事前バッファ行数を自動抑制します）：

```go
// ✅ 推奨：60〜120 fps を維持する写真グリッド
listbox.New(selected, items,
    listbox.Columns(3),
    listbox.MaxHeight(480),     // 仮想スクロール有効化（可視領域＋最小バッファのみマウント）
    listbox.Highlight(false),   // カスタムカード時の不要な選択レイヤー・アニメーションを省略
    listbox.StickyHeaders(true),
)

// 各セル内はブラーなしの Solid PhotoCard を使用
photocard.New(img,
    photocard.Solid(true),      // glass.Blur ゼロの純 GPU 角丸描画
    photocard.Title(item.Title),
)

// ❌ 非推奨：スクロールグリッド内の全カードに Lens と常時スイープ光を適用
// photocard.New(img, photocard.Lens(true), photocard.Lighting(photocard.LightingSweep))
```

### 3. グラス内では軽量バリアントを選び多重ブラーを防ぐ

内蔵の `tabs` と `segmented` の標準すりガラス、Liquid、Lens では、常時ガラスを描画するのは外枠だけです。静止時の選択部分はセグメントの色も含めて一度の塗りつぶしで描画します。長押し、ドラッグ、別の項目のタップ時だけラベルの上にレンズが現れます。Solid と独自の `LiquidWith` は従来の描画方法を維持します。

静止時もガラスで表示するには `tabs.Highlight(tabs.Glass)` または `segmented.Highlight(segmented.Glass)` を指定します。背景のサンプリングが増える場合があるため、スクロール中は Flat を推奨します。高コントラストまたは透明度の低減が有効な場合、どちらの指定でも不透明な塗りつぶしになります。

単純な固定行高の表には `MaxHeight` と `FixedRowHeight` を併用できます。`table.Highlight(table.Flat)` は選択行を一度の塗りつぶしで描画します。Glass は行全体の背景をサンプリングする場合があります。Sidebar と Pagination も Liquid と Lens では Flat が既定です。ガラス表示には `sidebar.Highlight(sidebar.Glass)` または `pagination.Highlight(pagination.Glass)` を指定します。

`slider.Highlight(slider.Flat)` と `toggle.Highlight(toggle.Flat)` では、静止時につまみのガラス描画を省きます。細い輪郭と接地影で両端の位置を示します。トラックと進捗部分にはそれぞれのマテリアルが適用されます。Glass では静止時もつまみにガラスを描画します。

`card`、`dialog`、`popover`、`sidebar` など既にグラス面を持つコンテナの内部では、追加の背景ブラーを発生させない子コントロールを選びます：
- ボタンは `button.Ghost`、`button.Link`、`button.Destructive`（いずれも `glass.Blur` なし）または標準 `Solid` を優先；
- 区切りには `separator`（0.5 DIP ヘアライン）を使用；
- ステータス表示には軽量な `badge` や `sitecheck.Dot` を使用。

### 4. 高密度ワークベンチ・省電力環境向け「ゼロブラーモード」を活用する
監視画面、IDE、大規模データテーブルや内蔵 GPU / バッテリー駆動環境では、カスタム `theme.Theme` でブラー半径を `0` に設定できます。Solid Glass 特有の上端ハイライト・ヘアライン・奥行き表現を保ったまま、背景ブラーパスを **0** に削減できます：

```go
fastLight := theme.Light()
fastLight.Blur = 0
fastLight.ControlBlur = 0

fastDark := theme.Dark()
fastDark.Blur = 0
fastDark.ControlBlur = 0

// 背景ブラー 0 パスのままシステムのライト／ダークに自動追従
c.SetThemes(fastLight.UI(), fastDark.UI())
```

### 5. ツリーを再構築せずインプレースでテーマを切り替える
GoGlass の全 49 コンポーネントはテーマをその場で切り替えられます。MyGo は `UpdateMaterial` で同じ要素の Glass のアニメーションを維持します。Lens は引き続き `liquid.PreserveInteraction` を使用します。
- **推奨**：`c.SetTheme(...)`、`c.SetThemes(...)`、またはリアクティブな `ui.Themed(themeSignal)` を使い、`ui.Dynamic` でビュー全体を破棄・再構築しないでください。
- **カスタム `LiquidWith` ファクトリ**：副作用のない純粋関数として `t theme.Theme` に応じた新しいマテリアル値を返すだけで、コンポーネント側がインタラクション状態を自動引き継ぎます。`WithInteraction()` 済みの同一インスタンスを複数コントロール間で共有しないでください。

### 6. システムのアクセシビリティ設定を尊重する
GoGlass と MyGo は以下のシステム設定へ自動的に最適化されます：
- **`ReduceTransparency`（透明度を下げる）**：背景ブラーと光学屈折シェーダーを自動で省略し、高コントラストな不透明サーフェスへフォールバック（GPU 負荷も大幅軽減）。
- **`ReduceMotion`（視差効果を減らす）**：スプリング変形、液体ウェーブ、連続スイープ演出を自動で抑制。
- 標準スキンオプションを利用し、独自 `Draw` / `PaintMaterial` を書く場合も `p.Preferences()` を必ず参照してください。

---

## 5. リリース前パフォーマンスチェックリスト

- [ ] **レイヤー分離**：`Lens` / `Liquid` はナビゲーション、フローティング操作バー、主要 CTA、一時オーバーレイに限定されているか？
- [ ] **多重グラスの排除**：`Liquid`/`Lens` コンテナの中に `Liquid`/`Lens` コントロールがネストされていないか？
- [ ] **同時表示予算**：1 ビューポート内の可視 `Lens` サーフェスは 3〜4 個以内に収まっているか？
- [ ] **リスト仮想化**：20 件を超える `listbox` / `table` で `MaxHeight` 仮想スクロールが有効で、行ごとに `Lens` を使っていないか？
- [ ] **アニメーションの節度**：非フォーカス領域に常時稼働の `LightSweep` / `OnFrame` ループが複数残っていないか？
- [ ] **インプレース切替**：ライト／ダーク切替が `ui.Dynamic` の再マウントではなく `ui.Themed` / `SetTheme` で行われているか？
- [ ] **フォールバック確認**：`ReduceTransparency` および `Blur = 0` モードでも視認性と階層感が保たれているか？
