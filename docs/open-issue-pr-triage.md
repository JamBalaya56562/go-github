# go-github Open Issue / PR 調査レポート

> 対象: **google/go-github**（フォーク: `JamBalaya56562/go-github`）／ 最終更新: **2026-12-26** ／ master: `84346de4`（v94.0.0）
>
> **今の情報だけ**を載せる。クローズ済みの Issue、マージ・クローズ済みの PR、古い経緯は残さない。実装・提出・レビュー・コメント投稿などの作業をするたびに更新する。

> **重要**: gmlewis が、**2026-12-31 の終わりでこのリポジトリのメンテナンスをやめる**と宣言した（[comment](https://github.com/google/go-github/issues/4636#issuecomment-8044460653)）。移行先の候補として `gh-api-oss` を作成済みだが、まだ正式ではない。詳しくは [#4636](#4636--discuss-the-future-of-this-repo)。

| 項目 | 件数 |
| --- | ---: |
| Open な Issue | 14（うち当フォーク 4） |
| Open な PR | 10（うち当フォーク 5） |
| 未提出ブランチ | 22 |

## 1. Open な PR

| PR | 内容 | 状態 |
| --- | --- | --- |
| [#4853](https://github.com/google/go-github/pull/4853)（当フォーク、`refactor/3644-create-impersonation-request`） | `refactor!`: `AuthorizationsService.CreateImpersonation` を既存の `CreateUserImpersonationRequest` の値渡しにし、`AuthorizationRequest` を削除（GHES 専用）（#3644） | gmlewis APPROVED・CI 合格。**2人目の承認待ち** |
| [#4869](https://github.com/google/go-github/pull/4869)（当フォーク、`feat/custom-property-regex`） | `feat`: `CustomProperty` に `Regex` を追加（#4868） | CI 合格。gmlewis と Not-Dhananjay-Mishra が APPROVED。**マージ待ち**。実際の API で未確認 |
| [#4871](https://github.com/google/go-github/pull/4871)（当フォーク、`feat/pin-issue-comment`） | `feat`: `IssuesService` に `PinComment`・`UnpinComment` を追加（#4870） | CI 合格。gmlewis と Not-Dhananjay-Mishra が APPROVED。**マージ待ち**。実際の API で確認済み |
| [#4873](https://github.com/google/go-github/pull/4873)（当フォーク、`feat/directory-readme`） | `feat`: ディレクトリの README を取得する `GetReadmeForDirectory` を追加（#4872） | CI 合格。gmlewis と Not-Dhananjay-Mishra が APPROVED。**マージ待ち**。実際の API で確認済み |
| [#4875](https://github.com/google/go-github/pull/4875)（当フォーク、`feat/dependency-review`） | `feat`: 2つのコミットの間の依存関係の差分を取得する `CompareDependencies` を追加（#4874） | CI 合格。gmlewis と Not-Dhananjay-Mishra が APPROVED。**マージ待ち**。実際の API で未確認（トークンなしでは 404） |
| [#4877](https://github.com/google/go-github/pull/4877)（adnanhjoy） | `feat!`: リポジトリと organization の interaction limits の更新に `Expiry` を追加（#4876） | 当方が APPROVED（12-26）。**メンテナーのレビュー待ち** |
| [#4878](https://github.com/google/go-github/pull/4878)（adnanhjoy） | `fix!`: SCIM ユーザーの応答の `groups` をデコードできるように修正 | 当方が APPROVED（12-26）。**メンテナーのレビュー待ち** |
| [#4879](https://github.com/google/go-github/pull/4879)（paulosouza9） | `fix`: `issues` イベントの `type`（`typed`・`untyped`）をデコードできるように修正 | 当方が APPROVED（12-26）。**メンテナーのレビュー待ち** |
| [#4880](https://github.com/google/go-github/pull/4880)（paulosouza9） | `fix`: `projects_v2_item` イベントの `changes` に、足りなかった3項目を追加 | 当方が APPROVED（12-26）。**メンテナーのレビュー待ち** |
| [#4881](https://github.com/google/go-github/pull/4881)（paulosouza9） | `fix`: `team` イベントの `changes.notification_setting` をデコードできるように修正 | 当方が APPROVED（12-26）。**メンテナーのレビュー待ち** |

- 10本とも、master とも、未提出の22本とも競合しない。#4879〜#4881 は互いに `github/messages_test.go` で競合する（テストの追加位置が同じため）。ほかの組は競合しない。
- gmlewis が 12-26 に、paulosouza9 にもレビューと承認を呼びかけた（[comment](https://github.com/google/go-github/pull/4853#issuecomment-8073320440)）。

## 2. 未提出ブランチ

master に rebase して確認し直し、1本ずつ提出する。どれも1コミットで、`84346de4` に rebase して origin に push 済み。テスト・vet・自動生成・metadata・schemafields は全22本で合格。lint は提出前にもう一度実行する。どれも実際の API では未確認。Open な PR とは競合しない。

| ブランチ | 内容 | 状態 |
| --- | --- | --- |
| `feat/ruleset-versions` | ルールセットの変更履歴の一覧と取得を、`RepositoriesService`（`ListRulesetVersions`・`GetRulesetVersion`）と `OrganizationsService`・`EnterpriseService`（どちらも `ListRepositoryRulesetVersions`・`GetRepositoryRulesetVersion`）に追加（破壊的変更なし。enterprise は GHEC と GHES だけ） | 確認済み |
| `feat/runner-labels` | self-hosted runner のラベルの取得・追加・置き換え・全削除・1件削除を、`ActionsService`（リポジトリと組織）と `EnterpriseService` に追加。計15メソッド（破壊的変更なし） | 確認済み |
| `feat/repository-security-advisories` | リポジトリのセキュリティアドバイザリの作成・取得・更新、脆弱性の非公開の報告、コメントの一覧・作成・取得・更新を `SecurityAdvisoriesService` に追加。計8メソッド（破壊的変更なし。`null` を送って値を消すことはできない） | 確認済み |
| `feat/issue-fields` | issue fields の一覧・作成・更新・削除を `OrganizationsService` と `UsersService` に、Issue ごとの値の一覧・追加・置き換え・削除を `IssuesService` に追加。計12メソッド。`IssueFieldValue` に `IssueFieldName` と `MultiSelectOptions` も追加（破壊的変更なし） | 確認済み |
| `feat/organization-budgets` | 組織の予算の一覧・取得・作成・更新・削除を `BillingService` に追加。計5メソッド（破壊的変更なし。更新で有効期限を消すことはできない） | 確認済み |
| `feat/related-issues` | Issue 同士の関連（`relates_to`）の一覧・追加・削除を `IssuesService` に追加。計3メソッド（破壊的変更なし） | 確認済み |
| `feat/user-repo-issue-types` | issue types の一覧・作成・更新・削除を `UsersService` に、一覧を `RepositoriesService` に追加。計5メソッド。型は組織版と共通（破壊的変更なし） | 確認済み |
| `feat/pages-deployments` | GitHub Pages のデプロイの作成・状態の取得・取り消しを `RepositoriesService` に追加。計3メソッド（破壊的変更なし） | 確認済み |
| `feat/dependabot-repository-access` | Dependabot がアクセスできるリポジトリの一覧・更新・既定の権限の設定を、組織と enterprise の両方について `DependabotService` に追加。計6メソッド（破壊的変更なし） | 確認済み |
| `feat/pull-request-creation-cap` | 1人が同時に開ける PR の数の上限の取得・更新（リポジトリと組織）と、リポジトリの例外リストの取得・追加・削除を `InteractionsService` に追加。計7メソッド（破壊的変更なし） | 確認済み |
| `feat/manage-attestations` | attestation の一括取得と削除（組織とユーザー）、attestation のあるリポジトリの一覧（組織）、作成（リポジトリ）を追加。計10メソッド（破壊的変更なし）。一括取得の応答は仕様の schema と例の形が違い、schema に合わせた（**実際の API で未確認**） | 確認済み |
| `feat/api-insights` | 組織の API 利用状況（全体・ユーザー・トークンやアプリ・ルート・時間ごと）の取得を `OrganizationsService` に追加。計9メソッド（破壊的変更なし）。`sort` を複数指定したときの送り方は**実際の API で未確認** | 確認済み |
| `feat/manage-personal-access-tokens` | 組織の fine-grained PAT の申請の一括承認・拒否、トークンのアクセスの取り消し（1件・一括）、対象リポジトリの一覧を `OrganizationsService` に追加。計5メソッド（破壊的変更なし）。一括の2件は成功時に 202 が返るため `*AcceptedError` を返す | 確認済み |
| `feat/code-scanning-autofix` | code scanning の autofix の状態の取得・作成・コミットと、複数のアラートをまとめて直す agentic autofix の開始を `CodeScanningService` に追加。計4メソッド（破壊的変更なし）。作成は 202 でも本文の autofix をエラーなしで返し、agentic autofix は成功時に `*AcceptedError` を返す | 確認済み |
| `feat/dependabot-updates` | Dependabot の更新の開始（1件・multi-ecosystem グループ）とジョブの取得、runner 設定の取得・更新を `DependabotService` に追加。計5メソッド（破壊的変更なし）。実行中のジョブがあると 202 が返るが、本文のジョブをエラーなしで返す | 確認済み |
| `feat/branch-protection-contexts-restrictions` | ブランチ保護の必須チェック（contexts）の追加・置き換え・削除と、push 制限の取得・無効化を `RepositoriesService` に追加。計5メソッド（破壊的変更なし） | 確認済み |
| `feat/custom-patterns-dry-runs` | secret scanning のカスタムパターンの試行（dry run）の開始・状態の取得・取り消しを、リポジトリ・組織・enterprise について `SecretScanningService` に追加。計9メソッド（破壊的変更なし。enterprise は GHEC だけ）。開始の要求の型は、対象リポジトリの指定が範囲ごとに違うので3つに分けた。開始と取り消しは 202 でも本文をエラーなしで返す | 確認済み |
| `feat/codeql-variant-analyses` | CodeQL の variant analysis（複数のリポジトリに CodeQL クエリを実行）の作成と、全体・リポジトリごとの結果の取得を `CodeScanningService` に追加。計3メソッド（破壊的変更なし） | 確認済み |
| `feat/copilot-code-review` | Copilot コードレビューの方針（enterprise・組織）・runner（組織）・設定（組織・リポジトリ）の取得と更新を `CopilotService` に、PR へのレビューの依頼を `PullRequestsService` に追加。計11メソッド（破壊的変更なし） | 確認済み |
| `feat/external-custom-properties` | 組織の外部カスタムプロパティ（GitHub App が書き込む値）の登録・一覧・値の更新・削除を `OrganizationsService` に追加。計6メソッド（破壊的変更なし）。登録の一覧の応答は仕様の schema と例の形が違い、schema に合わせた（**実際の API で未確認**） | 確認済み |
| `feat/enterprise-dependabot-alerts` | enterprise の Dependabot alerts の一覧 `ListEnterpriseAlerts` を追加（破壊的変更なし） | 確認済み |
| `feat/scoped-user-access-token` | 範囲を絞ったユーザーアクセストークンを作る `CreateScopedToken` と、`Authorization` の `ExpiresAt`・`Installation` を追加（破壊的変更なし） | 確認済み |

- 「確認済み」は、テスト・vet・metadata・schemafields・custom-gcl が通ったこと。
- `feat` の22本は、先に Issue を作り、PR に `Fixes` を付けて出す。
- 競合は次の7組だけ（検証済み: `git merge-tree`）。片方がマージされてから、もう片方を rebase して出す。
  - `feat/dependabot-updates` と `feat/dependabot-repository-access`（自動生成ファイルだけ。`go generate` で直る）
  - `feat/enterprise-dependabot-alerts` と `feat/dependabot-repository-access`（自動生成ファイルだけ。`go generate` で直る）
  - `feat/copilot-code-review` と、`feat/dependabot-updates`・`feat/dependabot-repository-access` のそれぞれ（2組。自動生成ファイルだけ。`go generate` で直る）
  - `feat/pages-deployments` と `feat/repository-security-advisories`（自動生成ファイルだけ。`go generate` で直る）
  - `feat/external-custom-properties` と、`feat/pages-deployments`・`feat/repository-security-advisories` のそれぞれ（2組。自動生成ファイルだけ。`go generate` で直る）

## 3. 次の候補

### 3.1 未対応の API（すぐ着手できる）

github.com の仕様にあって go-github に無い API は、手元の `feat` ブランチの133件を除いて49件（検証済み: OpenAPI と `//meta:operation` を照合。非推奨は除く）。どれも新しいメソッドの追加（`feat`）で破壊的変更ではない。次に調べるもの（件数以外は未調査。着手前に仕様と関連 PR を確認する）:

| 候補 | 件数 | 内容 |
| --- | ---: | --- |
| Copilot のチーム別カスタマイズと coding agent の方針 | 6 | チームの設定の取得・更新・削除、enterprise の方針の設定と対象組織の追加・削除 |
| code scanning の AI Scan | 4 | 組織とリポジトリの設定の取得・更新 |
| Issue の提案（suggestions） | 3 | 一覧・承認・却下 |
| 小さいもの | 7 | レビューの再依頼、レビューコメントへの返信、workflow run の承認履歴、runner のバージョンの期限（2件）、組織ロールの一括解除（2件） |
| クラスターのデプロイ記録の job | 2 | 作成と状態の取得 |
| 優先度が低いもの | 4 | Issue ごとの担当者の確認（リポジトリ単位の `IsAssignee` はある）、Markdown の raw、API のルート、planning statuses（preview） |
| agent automations・agent merge | 23 | 自動化の管理（20件、preview）と agent merge の設定（3件）。preview は仕様が変わりやすいので後回し |

### 3.2 #98・#3644 の続き

| 候補 | 内容 | 待つもの |
| --- | --- | --- |
| #98 の第4段階 | 読み取りだけの結合テストを増やす（ページ送り → エラー型 → 302 → media type → 主要サービスの Get 系）。小さな PR に分ける | なし（実行にはトークンを使う許可が毎回必要） |
| `Hook` の分割（#3644） | リポジトリと組織の作成・編集の4メソッドが応答用の型を流用。リポジトリの編集で `add_events`・`remove_events` を送れない。**効果が大きい** | なし |
| `CustomProperty` の分割（#3644） | 応答用の型を流用。`url`・`source_type` は要求の仕様に無い。`null` を送って値を消せない | なし |
| `Organization` の分割（#3644） | `Organizations.Edit`、約30項目 | なし |
| `EnterpriseSecurityAnalysisSettings` の分割（#3644） | 更新で送れない項目が3つ、余分な項目が1つ。廃止予定の API なので効果は小さい。GHEC と GHES 3.23 の仕様に残っているので削除はしない | なし |

## 4. Open な Issue

| Issue | 内容 | 当フォークの対応 |
| --- | --- | --- |
| [#98](https://github.com/google/go-github/issues/98) | 結合テストの追加 | **進行中**（第4段階が残り） |
| [#310](https://github.com/google/go-github/issues/310) | 結合テストの自動実行 | 進めない（gmlewis の判断） |
| [#3005](https://github.com/google/go-github/issues/3005) | GitHub App の認証を本体でサポート | クローズ提案の候補 |
| [#3644](https://github.com/google/go-github/issues/3644) | ポインタ引数を値渡しに | **進行中**（主力） |
| [#3761](https://github.com/google/go-github/issues/3761) | enterprise / organization のメソッド名の統一 | メンテナの方針待ち |
| [#3939](https://github.com/google/go-github/issues/3939) | AI による低品質な PR への対策 | 着手できるが優先度は低い |
| [#4237](https://github.com/google/go-github/issues/4237) | github.com 以外の対応をオプションに分離 | メンテナの方針待ち |
| [#4334](https://github.com/google/go-github/issues/4334) | 廃止されたエンドポイントの扱い | ほぼ解決済み |
| [#4636](https://github.com/google/go-github/issues/4636) | リポジトリの今後 | **12-31 でメンテナンス終了の宣言**。`gh-api-oss` を作成し、運営体制を提案済み。**反応待ち**。README の告知はマージ済み |
| [#4868](https://github.com/google/go-github/issues/4868) | `CustomProperty` に `Regex` を追加（当フォークが作成） | #4869 で解決予定 |
| [#4870](https://github.com/google/go-github/issues/4870) | `IssuesService` に `PinComment`・`UnpinComment` を追加（当フォークが作成） | #4871 で解決予定 |
| [#4872](https://github.com/google/go-github/issues/4872) | ディレクトリの README を取得する `GetReadmeForDirectory` を追加（当フォークが作成） | #4873 で解決予定 |
| [#4874](https://github.com/google/go-github/issues/4874) | 2つのコミットの間の依存関係の差分を取得する `CompareDependencies` を追加（当フォークが作成） | #4875 で解決予定 |
| [#4876](https://github.com/google/go-github/issues/4876) | リポジトリと organization の interaction limits に `expiry` を追加（adnanhjoy） | #4877 で解決予定 |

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

| 許可リスト | 今の master | #4853 のマージ後 |
| --- | ---: | --- |
| `body-allowed-pointer-types` | 8 | 7: `ConfigApplyOptions`・`ConfigSettings`・`CustomProperty`・`EnterpriseSecurityAnalysisSettings`・`Hook`・`IssueImportRequest`・`Organization` |
| `body-allowed-wrong-names` | 1 | 1: `ConfigApplyOptions` |

- `ConfigApplyOptions`・`ConfigSettings` は GHES の管理用。前者は要求・応答・クエリで共用、後者は仕様に項目の定義が無い。
- `IssueImportRequest` は api.github.com の OpenAPI に載っていない。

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

### #4636 — Discuss the future of this repo

- **宣言（gmlewis, 12-24・12-25 編集, [comment](https://github.com/google/go-github/issues/4636#issuecomment-8044460653)）**: 2026-12-31 の終わりでメンテナンスをやめ、リポジトリを「ARCHIVED」と表示する（正式なアーカイブの権限は無い）。理由は、PR が増え続けていること（v94.0.0 のあとだけで24本）と、月 5,000 ドルのスポンサーが現れなかったこと。
- **移行先の候補**: [gh-api-oss](https://github.com/gh-api-oss)（12-25 に当フォークが作成。2要素認証は必須）。stevehipwell と Not-Dhananjay-Mishra を Owner として招待し、Not-Dhananjay-Mishra は承諾済み、stevehipwell は**承諾待ち**。[gh-api-oss/go-github](https://github.com/gh-api-oss/go-github) は google の master と同じ内容の fork で（`84346de4`）、default branch は `main`。合意できるまで変更も案内もしない。
- **当フォーク**: [aletheia-works/go-github](https://github.com/aletheia-works/go-github) は、`gh-api-oss` への移転がまとまらない場合の**備え**（google の `84346de4` を取り込み済み。違いはモジュール名と README だけ）。公式の後継とは名乗らない。
- **stevehipwell（12-25, [comment](https://github.com/google/go-github/issues/4636#issuecomment-8060258339)）**: 運営体制のはっきりしないリポジトリを公式の fork にすると、コミュニティが分裂する。年末に急いで決めるのも良くない。Not-Dhananjay-Mishra も同意（移転は一度で済ませたい）。
- **当フォークの提案（12-25, [comment](https://github.com/google/go-github/issues/4636#issuecomment-8061976480)）**: Owner は2人以上、PR には作成者以外のメンテナー1人以上の承認、破壊的変更と Owner の追加は Issue で合意、対象は go-github から。**反応待ち**。
- **合意後にすること**: モジュール名の変更、`tests.yml` の対象ブランチを `master` から `main` に変更（今は `main` でテストが動かない）、README などに残る `master` の修正、README の「ARCHIVED」の告知の削除（google から同期したので今も表示されている）、Issues と Private vulnerability reporting の有効化、google の README の告知に移転先を追加する PR。google の master との同期。
- **gmlewis の予定（12-25, [comment](https://github.com/google/go-github/issues/4636#issuecomment-8053391650)）**: Issue と PR を自動で閉じる（方法は未定）。残っている Issue と PR はすべて手動で閉じる。README の告知（ARCHIVED、移転先は #4636 で議論中）は master に入った。
- **aletheia-works 版のモジュール名**: `github.com/aletheia-works/go-github` に変更済み（master `cc57cc3e`）。そのため `replace` では使えず、import の書き換えが必要（検証済み）。
- **aletheia-works 版で残っていること**: タグとリリースが無い（`otel`・`scrape` は、リリースするまで外から使えない）。
- **aletheia-works 版の Open な PR**（移転先が決まるまでマージしない。`gh-api-oss` に決まれば、そちらに出し直す）: [aletheia-works/go-github#2](https://github.com/aletheia-works/go-github/pull/2)（CONTRIBUTING.md から Google の CLA とセキュリティ報告先を外す）。[aletheia-works/go-github#3](https://github.com/aletheia-works/go-github/pull/3)（Codecov を外し、`script/coverage.sh` でカバレッジを測る。本体が 98% を下回ると CI が失敗）。互いに競合しない。
- **影響**: 直近の PR はすべて gmlewis がマージしている。Open な5本は 12-31 までに承認とマージが必要。未提出の22本は、期限内に出すか、移行先で出すかを決める。
