# go-github 調査レポート

> 対象: **google/go-github**（01-01 で終了）と、移行先の **gh-api-oss/go-github** ／ フォーク: `JamBalaya56562/go-github` ／ 最終更新: **2027-01-01** ／ google の最終 master: `c59368aa`（v94.0.0 以降）
>
> **今の情報だけ**を載せる。古い経緯は残さない。実装・提出・レビュー・コメント投稿などの作業をするたびに更新する。

> **重要**: google/go-github は **2027-01-01 に事実上アーカイブ**された（README に ARCHIVED の告知。GitHub 上の正式なアーカイブではない）。Open な Issue と PR はすべて閉じられ、新しい Issue と PR は workflow が自動で閉じる。**閉じられた課題は捨てずに、`gh-api-oss/go-github` で続ける。**

| 項目 | 状態 |
| --- | --- |
| google の Open な Issue・PR | 0・0 |
| 未提出ブランチ | 5（`gh-api-oss` で出す） |
| 引き継ぐ課題 | 9（§4） |

## 1. google/go-github の最終状態

- **最後のマージ（01-01）**: #4949（`GetRunID` の nil 対策）、#4945（Dependabot の runner 設定）、#4948（自動クローズの workflow）。最終 master は `c59368aa`。最後のリリースは v94.0.0（12-23）で、**それ以降に master に入った変更はリリースされていない**。
- **マージされずに閉じられた PR**: #4925（GHES のライセンスを multipart で送る `fix!`。テスト不足を指摘済み）、#4942（`Link` ヘッダー内のカンマ）。必要なら `gh-api-oss` で出し直してもらう。
- **閉じられた Issue**: #98・#310・#3005・#3644・#3761・#3939・#4237・#4334・#4636（すべて 01-01、gmlewis が手動でクローズ）。内容は §4 に残してあり、`gh-api-oss` で続ける。
- **当フォークが 12 月に出した PR**: すべてマージ済み。Open のまま残ったものはない。
- **自動クローズの対象外**: gmlewis・JamBalaya56562・Not-Dhananjay-Mishra・alexandear・stevehipwell・willnorris（#4948）。

## 2. 未提出ブランチ

5本すべて1コミットで、google の master `d7233d31` の上にあり、origin に push 済み。5本ともテスト・vet・自動生成・metadata・schemafields・lint（0 issues）に合格（12-31）。最終 master `c59368aa` とは競合しない（検証済み: `git merge-tree`、01-01）。`gh-api-oss` で出す前に、移行先の `main` に rebase して検証し直す。

| ブランチ | 内容 | 状態 |
| --- | --- | --- |
| `feat/manage-attestations` | attestation の一括取得と削除（組織とユーザー）、attestation のあるリポジトリの一覧（組織）、作成（リポジトリ）を追加。計10メソッド（破壊的変更なし）。一括取得の応答は仕様の schema と例の形が違い、schema に合わせた（**実際の API で未確認**） | 確認済み |
| `feat/api-insights` | 組織の API 利用状況（全体・ユーザー・トークンやアプリ・ルート・時間ごと）の取得を `OrganizationsService` に追加。計9メソッド（破壊的変更なし）。`sort` を複数指定すると `sort=a&sort=b` と送るが、同じ形は `/advisories` の `cwes` では最後の値しか効かなかった（#4898 で `comma` に修正された）。**提出前に送り方を見直す** | 確認済み |
| `feat/custom-patterns-dry-runs` | secret scanning のカスタムパターンの試行（dry run）の開始・状態の取得・取り消しを、リポジトリ・組織・enterprise について `SecretScanningService` に追加。計9メソッド（破壊的変更なし。enterprise は GHEC だけ）。開始の要求の型は、対象リポジトリの指定が範囲ごとに違うので3つに分けた。開始と取り消しは 202 でも本文をエラーなしで返す | 確認済み |
| `feat/copilot-code-review` | Copilot コードレビューの方針（enterprise・組織）・runner（組織）・設定（組織・リポジトリ）の取得と更新を `CopilotService` に、PR へのレビューの依頼を `PullRequestsService` に追加。計11メソッド（破壊的変更なし） | 確認済み |
| `feat/external-custom-properties` | 組織の外部カスタムプロパティ（GitHub App が書き込む値）の登録・一覧・値の更新・削除を `OrganizationsService` に追加。計6メソッド（破壊的変更なし）。登録の一覧の応答は仕様の schema と例の形が違い、schema に合わせた（**実際の API で未確認**） | 確認済み |

- 「確認済み」は、テスト・vet・自動生成・metadata・schemafields・lint（custom-gcl）が通ったこと。
- `feat` の5本は、`gh-api-oss` で Issue と PR を受け付けられるようになってから出す（§5 の設定が先）。
- `feat/dependabot-runner-settings` は、同じ2エンドポイントが #4945 で master に入ったので削除した（01-01）。
- `feat/custom-patterns-dry-runs` の 202 の処理は、自前のヘルパーから共通の `s.client.doAccepted` に置き換えた（12-31）。
- **実際の API での確認（12-31、読み取りだけ）**: 型と一致したのは、`feat/dependabot-runner-settings` の GET（fork と `gh-api-oss/go-github`、200）、`feat/copilot-code-review` のリポジトリ設定の GET（同、200）、`feat/external-custom-properties` の登録一覧の GET（`aletheia-works`・`gh-api-oss`、200 で `[]`。トップレベルが配列であることだけ確認）。確かめられなかったもの: `feat/api-insights`（両組織で 404。`sort` の複数指定の送り方は未確認のまま）、`feat/copilot-code-review` の組織向け（403、機能が使えない）、`feat/manage-attestations`（404）、外部カスタムプロパティのスキーマの GET（404）。`feat/custom-patterns-dry-runs` と書き込み系は未実行。
- 5本どうしの競合はない（検証済み: `git merge-tree`）。
- 他の人の PR で master に入ったため削除したブランチ（12-29）: `feat/ruleset-versions`（#4915）・`feat/issue-fields`（#4912・#4914）・`feat/dependabot-repository-access`（#4919）・`feat/manage-personal-access-tokens`（#4916）・`feat/security-advisory-comments`（#4934、12-31）。似た追加が続いているので、提出前に master と Open な PR に同じエンドポイントが無いか確かめる。

## 3. 次の候補

### 3.1 未対応の API（すぐ着手できる）

github.com の仕様にあって go-github に無い API の候補。範囲と件数は着手前に最新 master、公式 OpenAPI、関連する Open PR と再照合する。

| 候補 | 件数 | 内容 |
| --- | ---: | --- |
| Copilot のチーム別カスタマイズと coding agent の方針 | 6 | チームの設定の取得・更新・削除、enterprise の方針の設定と対象組織の追加・削除 |
| code scanning の AI Scan | 4 | 組織とリポジトリの設定の取得・更新 |
| Issue の提案（suggestions） | 3 | 一覧・承認・却下 |
| 小さいもの | 7 | レビューの再依頼、レビューコメントへの返信、workflow run の承認履歴、runner のバージョンの期限（2件）、組織ロールの一括解除（2件） |
| クラスターのデプロイ記録の job | 2 | 作成と状態の取得 |
| 優先度が低いもの | 3 | Issue ごとの担当者の確認（リポジトリ単位の `IsAssignee` はある）、Markdown の raw、API のルート（planning statuses は #4910 で対応済み） |
| agent automations・agent merge | 23 | 自動化の管理（20件、preview）と agent merge の設定（3件）。preview は仕様が変わりやすいので後回し |

### 3.2 #98・#3644 の続き

| 候補 | 内容 | 待つもの |
| --- | --- | --- |
| #98 の第4段階 | 読み取りだけの結合テストを増やす（ページ送り → エラー型 → 302 → media type → 主要サービスの Get 系）。小さな PR に分ける | なし（実行にはトークンを使う許可が毎回必要） |
| `Hook` の分割（#3644） | リポジトリと組織の作成・編集の4メソッドが応答用の型を流用。リポジトリの編集で `add_events`・`remove_events` を送れない。**効果が大きい** | なし |
| `Organization` の分割（#3644） | `Organizations.Edit`、約30項目 | なし |
| `EnterpriseSecurityAnalysisSettings` の分割（#3644） | 更新で送れない項目が3つ、余分な項目が1つ。廃止予定の API なので効果は小さい。GHEC と GHES 3.23 の仕様に残っているので削除はしない | なし |

## 4. 引き継ぐ課題（google では 01-01 にクローズ）

google では閉じられたが、**`gh-api-oss/go-github` で続ける**。移行先で Issue を有効にしたら、必要なものを Issue として立て直す。番号は google のもの。

| Issue | 内容 | 移行先での扱い |
| --- | --- | --- |
| [#98](https://github.com/google/go-github/issues/98) | 結合テストの追加 | **続ける**（第4段階が残り） |
| [#310](https://github.com/google/go-github/issues/310) | 結合テストの自動実行 | 方針を決め直せる（google では gmlewis が反対していた） |
| [#3005](https://github.com/google/go-github/issues/3005) | GitHub App の認証を本体でサポート | 方針を決め直せる（google では外部ヘルパーの案内で対応） |
| [#3644](https://github.com/google/go-github/issues/3644) | ポインタ引数を値渡しに | **続ける**（主力） |
| [#3761](https://github.com/google/go-github/issues/3761) | enterprise・組織のメソッド名の統一 | 合意が先 |
| [#3939](https://github.com/google/go-github/issues/3939) | AI 利用の PR への注意 | PR テンプレートの追加が残り |
| [#4237](https://github.com/google/go-github/issues/4237) | github.com 以外の接続先を `github.With<THING>` に | 設計の合意が先 |
| [#4334](https://github.com/google/go-github/issues/4334) | metadata の扱い | `tools/metadata` に URL の照合を入れる件が残り |
| [#4636](https://github.com/google/go-github/issues/4636) | リポジトリの今後 | §5 で進める |

### #98 — Add integration tests ／ #310 — Automatically run integration tests

- **方針（gmlewis, 12-21, [comment](https://github.com/google/go-github/issues/310#issuecomment-7887533943)）**: 結合テストは常に手動で、開発者自身のトークンで実行する。定期実行の workflow と、専用アカウントのトークンの登録には反対。悪意のある変更を見張る負担が増えるため。
- **済み**: 壊れていたテストの修正（#4810）と、書き込みは `GITHUB_TEST_WRITE=true` のときだけにする変更（#4828）。
- **残り**: 第4段階（読み取りだけのテストの追加）。#98 は終わりのない追跡用の Issue なので、PR は `Updates #98` にする。
- 書き込みありの実行は未検証。`Users_*` の3本はプロフィール・メール・SSH 鍵を書き換えるので注意。
- stargazers と watchers の一覧は、GitHub 側の変更で admin と collaborator だけが読める。テストは自分の一時リポジトリで行う。

### #3005 — Add first party support for Github App

- JWT やトークン更新を本体に入れる案は、依存を増やさない方針で gmlewis が却下。代わりに `ghinstallation` と `go-githubauth` を README で案内済み。
- 認証の切り替えを楽にする API の案は、具体的な提案が出ないまま 2024-09 から止まっている。
- 次の一手: 「外部ヘルパーと README で対応済み」と整理して、クローズを提案できる。

### #3644 — Refactor codebase to use value parameters instead of pointers

**残り**（検証済み: master の `.golangci.yml` を数えた）

| 許可リスト | 件数 | 項目 |
| --- | ---: | --- |
| `body-allowed-pointer-types` | 4 | `ConfigApplyOptions`・`EnterpriseSecurityAnalysisSettings`・`Hook`・`Organization` |
| `body-allowed-wrong-names` | 1 | `ConfigApplyOptions` |

- `ConfigApplyOptions` は GHES の管理用で、要求・応答・クエリで共用している。
- 12-28 に `CustomProperty`（#4909）・`IssueImportRequest`（#4913）・`ConfigSettings`（#4917）が他の人の PR で片付いた。

**進め方**
- 着手前に、ほかの人の Open PR と担当を確認する。担当の可否はメンテナが決める。
- 必須の項目は非ポインタにして `omitempty` を外す。任意のスライスは `omitzero`（空配列を送れるように）。
- 応答用の型を流用していれば専用の型を作り、作成と更新で仕様が違えば最初から分ける。
- 名前は `Options` → `Request`、`Edit` → `Update` など公式ドキュメントに合わせる。非推奨のラッパーは残さない。
- 値渡しにすると schemafields の対象になる。警告は仕様に合わせて直すか、理由を書いて `tools/schemafields/exceptions.txt` に追加する。
- `example/`（別モジュール）と `test/integration/`（`go vet -tags integration`）への影響も確認する。

### #3761 — Consistent naming for enterprise & organization scoped functions

- `GetOrganizationUsageReport` と `GetOrgAICreditUsage`、`ListAlertsForOrg` と `ListEnabledReposInOrg` のように、表記と語順が混在している。
- CONTRIBUTING.md には「サービスが表すスコープはメソッド名で繰り返さない」とあるが、`Org` と `Organization` のどちらにするか、語順をどうするかは決まっていない。
- 2025-10 から止まっている。大規模な改名になるので、合意が無いうちは着手しない。

### #3939 — Before contributing AI slop PRs to this repo...

- CONTRIBUTING.md の Tips の追加は済み。残りは `.github/pull_request_template.md`（説明と、AI 利用の開示欄）で、まだ無い。
- gmlewis は PR を歓迎しているが、文書が長くなることを心配している。出すなら短くする。

### #4237 — Move compatibility for non github.com targets to `github.With<THING>` options

- クライアントが対応する API バージョンの範囲を持ち、範囲外なら `ErrUnsupportedAPIVersion` を返す仕組みは #4246 で導入済み。既定は 2022-11-28。
- 残り: 既定のバージョンを利用者が選ぶオプション、`WithAdvancedServer`・`WithEnterpriseCloud`、`WithEnterpriseURLs` の非推奨化。
- 2026-05 から止まっている。設計の合意が先。

### #4334 — Metadata question

- 方針は決着: 廃止されたエンドポイントは**消さずに非推奨にする**。GHES の利用者が多いため。例に挙がった env secrets のメソッドと、非推奨の表示の自動化は対応済み。
- 残り: `//meta:operation` の URL とコードの URL を照合する検査。gmlewis は、別のツールではなく `tools/metadata` に入れるよう求めている。

## 5. 移行先: gh-api-oss/go-github

**現状（01-01 確認）**

- 組織 [gh-api-oss](https://github.com/gh-api-oss): Owner は JamBalaya56562 と Not-Dhananjay-Mishra。stevehipwell への Owner の招待は**承諾待ち**（12-25 から）。2要素認証は必須。プランは Free。リポジトリは `go-github` と `.github`。
- [gh-api-oss/go-github](https://github.com/gh-api-oss/go-github): google の fork。既定ブランチは `main` で、google の最終 master `c59368aa` と同じ内容（01-01 に同期）。Open な Issue・PR は 0。タグとリリースは無い。
- `aletheia-works/go-github` は**もう存在しない**（API が 404。組織のリポジトリ一覧にも無い）。備えの fork は無くなり、移行先は `gh-api-oss` だけ。そこにあった PR #2（CONTRIBUTING.md から Google の CLA とセキュリティ報告先を外す）と #3（Codecov を外す）の内容は、`gh-api-oss` で作り直す。
- google の README は、移行先を「#4636 で議論中」と書いたまま。#4636 は閉じられ、`gh-api-oss` を正式な後継とする合意は**まだ無い**（stevehipwell は、運営体制がはっきりしないまま公式の fork にすることに反対していた）。

**いま動かない・危ないところ（すべて検証済み: API と `main` の内容）**

- **自動クローズの workflow が `main` に入っていて有効**（`close-new-issues`・`close-new-prs`）。このままだと、対象外の6人以外が出した PR は自動で閉じられる。**最初に消す**。
- `tests.yml` の対象ブランチが `master` のままで、`main` への push や PR ではテストが動かない（`linter.yml` は動く）。
- Issue が無効（`has_issues: false`）。引き継ぐ課題を立てられない。
- `main` にブランチ保護もルールセットも無い。
- private vulnerability reporting が無効。
- モジュール名が `github.com/google/go-github/v94` のまま。
- README に google の ARCHIVED の告知が残っている。

**これからやること（順番の案）**

1. 自動クローズの workflow を消す。`tests.yml` の対象を `main` にする。**ブランチ `chore/enable-main-workflows`（`2d1498bf`）を用意し、fork に push 済み。`actionlint` は合格。[gh-api-oss/go-github#2](https://github.com/gh-api-oss/go-github/pull/2) として提出（01-01）。この PR で `tests` が `main` 宛ての PR で起動することを確認。作成者以外（Not-Dhananjay-Mishra）の承認とマージ待ち。**
2. README の ARCHIVED の告知を外し、`master` へのリンクを直す。CONTRIBUTING.md から Google の CLA とセキュリティ報告先を外す。Codecov を外すか、設定し直す。
3. Issue と private vulnerability reporting を有効にし、`main` を保護する（PR 必須、作成者以外の承認1人、必須のチェック）。
4. モジュール名を決めて変更し、最初のリリースを出す（v94.0.0 以降に google の master に入った変更も、ここで初めてリリースされる）。
5. 引き継ぐ課題（§4）を Issue に立て直し、未提出の5本（§2）を出す。
6. 運営体制（Owner 2人以上、作成者以外の承認、破壊的変更は Issue で合意）を文書にする。google の README に移行先を載せてもらえるか、gmlewis に相談する（自動クローズの対象外なので PR は出せる）。
