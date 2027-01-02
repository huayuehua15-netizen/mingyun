# 命云 MingYun

[![CI](https://github.com/huayuehua15-netizen/mingyun/actions/workflows/ci.yml/badge.svg)](https://github.com/huayuehua15-netizen/mingyun/actions/workflows/ci.yml)

开源的 AI 七术排盘平台：六爻、大六壬、紫微斗数、小六壬、梅花易数、奇门遁甲、八字四柱。盘面由确定性 Go 引擎计算，解读交给可自主配置的 OpenAI 兼容模型；没有配置模型时，站点仍可排盘，并给出只列事实、不判吉凶的离线摘要。

**技术栈**：Vue 3 + TypeScript / Go 1.25 / Docker Compose / GitHub Actions

## 当前状态

当前**七术主链路均已打通**：六爻铜钱摇卦 / 手动录入，大六壬月将加时起课，紫微斗数按公历或农历生辰排命盘；小六壬按农历月日时落六宫，梅花支持时间起卦与两组报数，奇门按节气与符头起时家转盘；八字以立春换年、节令换月排四柱，配十神藏干、旺衰格局用神与大运。每条链路都走同一套结构：Go 确定性排盘 → 扁平 facts → AI 四段流式解读 / 离线摘要；首轮解读完成后，可以沿同一张盘继续追问，不重新起盘。

大六壬的九宗门、紫微的辅星与流年、奇门的格局与十干克应仍有规则覆盖边界，详见下文“已知边界”。

| 模块 | 状态 |
|---|---|
| `paipan/calendar` 历法层（干支、节气、月将、旬空、真太阳时、子初换日） | ✅ |
| `paipan/liuyao` 六爻（八宫、纳甲、六亲、六神、世应、伏神、旺衰、动变、通用取用神） | ✅ v0.2.0 |
| `paipan/daliuren` 大六壬（天地盘、四课、三传九宗门、十二天将、六亲、神煞、课体） | ✅ v0.1.1 |
| `paipan/ziwei` 紫微斗数（命身宫、五行局、十四主星、常用辅星、生年四化、十二宫、大限） | ✅ v0.1.1 |
| `paipan/xiaoliuren` 小六壬（月日时起课、六宫属性、落宫与近事窗口） | ✅ v0.1.0 |
| `paipan/meihua` 梅花易数（时间卦 / 报数卦、本互变、动爻、体用生克） | ✅ v0.1.0 |
| `paipan/qimen` 奇门遁甲（节气定局、符头定元、地盘三奇六仪、值符值使、九星八门八神） | ✅ v0.1.0 |
| `paipan/bazi` 八字四柱（立春换年、节换月、十神藏干、纳音、十二长生、旺衰格局用神、胎元命宫身宫、神煞、起运大运） | ✅ bazi-1.0.0 |
| `apps/api` 单二进制（`serve` / `calendar` / `paipan`） | ✅ |
| HTTP API：七术排盘、盘面详情、列表、历法、能力清单、SSE 解读与同盘追问 | ✅ |
| 模型中心：10 家预置服务商 + 自定义 OpenAI 兼容接口、连接测试、热切换、Key 脱敏 | ✅ |
| `apps/web` 游戏化五场景（山门 / 案上起盘 / 卦历 / 七术 / 模型）、七卷行卷、七套盘面、自动留档、完整盘面与解读详情、同盘追问、SSE 解读 | ✅ |
| 盘面与模型配置文件持久化（`data/mingyun.db`、`data/ai-settings.json`，Docker 命名卷 `mingyun-data`） | ✅ |
| AI 解读（OpenAI 兼容 SSE、按术数分流的提示词与校验、同一张盘内追问、离线兜底） | ✅ |
| 解读缓存（同一盘面 + 同一问题 + 同一模型直接回放，不调用模型）与按天额度（可选） | ✅ |
| Docker Compose（API + Nginx 静态站） | ✅ |
| PostgreSQL / Redis 持久化、账号与多租户 | ⏳ |

> 盘面落 SQLite（`data/mingyun.db`，WAL 模式，单文件内置，不需要额外容器）。首次启动会自动把同目录下旧的 `data/charts.json` 幂等并入，旧文件原样保留可回滚；需要退回文件存储时设 `MINGYUN_STORE=file`。多副本部署仍需共享 `mingyun-data` 卷。

> 对话记录、解读缓存与按天用量都在同一个 `mingyun.db` 里。额度默认**不限额**，只有配了 `MINGYUN_DAILY_INTERPRET` / `MINGYUN_DAILY_FOLLOWUP` 才生效；退回 `MINGYUN_STORE=file` 时三张表自动降级为「不记录、不缓存、不限额」，解读照常可用。

**已知边界**：大六壬三传的涉害深浅、伏吟中末传、返吟无克取驿马、别责 / 八专采用通行简化取法，`school` 会记录流派开关；九宗门“每门 ≥15 例”的人工核对集尚未补齐。紫微已实现十四主星、常用辅星、生年四化和大限，流年与部分辅星表尚未展开；与专业软件 ≥200 例的逐字段对齐也仍在补测。小六壬只做月日时起课，小吉取木 / 六合存在流派差异，`school` 已记录；梅花采用通行 8×8 卦名表，体用以“动爻所在卦为用”，报数固定两组或三组；奇门采用拆补法、符头定元、天禽寄坤、九星顺时针、八门顺时针布、八神阳顺阴逆，不含超神接气置闰、十干克应、格局与用神体系；八字旺衰取“得令 + 得地 + 得势”粗算参考口径，用神默认扶抑派、调候只给寒暖提示，从格候选只标注不裁决，不含流年细断与神煞全表，`school` 已逐项记录。七术都能稳定出盘并完成四段解读，但不要把当前版本当作专业排盘软件的完全替代。

## 页面

界面走「云青 · 月华」这套道教仙气视觉语言，分**色板**与**形制**两层。色板：月白底、墨青字、苍青做强调（**已全面弃用朱砂红**），紫宸只用于星象与节气、缃香金只用于月相与星点；夜观与昼景两套皮肤可在顶栏切换，选择记在本机。形制：全站底层是夜观星野——星点与星官连线（北斗、织女、河鼓、心宿）、云带、远山、按农历日推算的月相，并以多层雾带遮住部分星点，让边界与星芒自己化开；选术不用按钮行，改**式盘**（外盘双环 + 十二地支刻 + 八卦文，七术按方位环布，中宫显当前，形制取六壬式盘与罗盘）；标题做**匾额**（发丝线 + 宽字距刻本宋体），问事区做**界行表文**（横界 + 左侧竖排题签），分区标签做**题签**（小字宽距，无底色胶囊），主要按钮做**符形**（弧线收角的异形）；区块**不围边框**，只在上缘留一条两端淡出的「界首线」，靠明度差与柔光分层，转角取非对称折角而非直角或圆角。盘面转青灰同层级，标题用宋体、正文与数字走黑体等宽；六个入口固定在顶栏与移动端 dock：案头（工作台）、起盘、卦历、图鉴、教学、模型；仍不使用霓虹发光与 3D。

山门与六卷行卷：

<img src="docs/preview/six-methods-home.png" width="760" alt="山门与六术说明">
<img src="docs/preview/six-methods-home-bottom.png" width="760" alt="六卷均已开卷">

案上起盘。六爻保留铜钱六摇与逐爻生长；大六壬按时刻起课，紫微按生辰排命盘；小六壬按农历月日时落六宫，梅花可时间起卦或报数起卦，奇门按节气起九宫，八字按生辰与性别排四柱大运：

<img src="docs/preview/final-cast.png" width="760" alt="六爻起卦与盘面">

六爻、小六壬、梅花、奇门的“所问之事”是可换行、随内容增高的文本域，适合把前因后果写清楚；下方都放了“考试 / 比赛 / 面试 / 合作”快捷问法，点一下填入，不用从空白开始想问题：

<img src="docs/preview/near-term-chips.png" width="760" alt="近期考试、比赛快捷问法">

<img src="docs/preview/daliuren-cast.png" width="520" alt="大六壬起课表单">
<img src="docs/preview/daliuren-board.png" width="520" alt="大六壬天地盘与三传">

<img src="docs/preview/ziwei-cast.png" width="520" alt="紫微生辰表单">
<img src="docs/preview/ziwei-board.png" width="520" alt="紫微十二宫盘">

<img src="docs/preview/xiaoliuren-board.png" width="520" alt="小六壬月日时三宫与六宫盘">
<img src="docs/preview/meihua-board.png" width="520" alt="梅花本卦、互卦、变卦与体用">
<img src="docs/preview/qimen-board.png" width="520" alt="奇门九宫、星门神与近事用神">

盘面落定：六爻从下往上逐爻写入、爻线自左向右画出，其余六术的宫格与三段按次序浮入；解读面板最后落定：

<img src="docs/preview/board-motion.gif" width="520" alt="六爻盘面逐爻写入与解读落定">

起盘成功即自动收入「卦历」，落一枚「录」印；解读完成后再补写解读与时间，给出再问 / 翻历史的下一步：

<img src="docs/preview/case-seal.png" width="760" alt="起盘自动留档">

卦历：七术共用同一条记录流。每次起盘自动留档（含未解读/失败的记录），保存完整盘面、关键事实与当时解读；支持搜索、按状态筛选、展开详情、翻回原盘、导出 / 导入 JSON、删除与清空。本机卦历以浏览器 localStorage 为主（最多 100 则），服务端同步保存盘面、所问之事与解读、追问原文，可按盘补回：

<img src="docs/preview/six-methods-archive.png" width="760" alt="六术卦历列表">
<img src="docs/preview/archive-motion.gif" width="520" alt="卦历纸页展开与错峰入场">

同盘追问：首轮四段完成后，在盘面下方沿同一张盘继续问，不重新起盘。追问沿用原盘 facts 与已发生对话，仍做盘面事实硬校验；最多 6 轮；同一事项换角度、补背景、重复追问都继续答，只有换对象或换另一件事才提示另起一盘。追问记录写入同一条卦历：

<img src="docs/preview/followup.png" width="760" alt="同盘追问">
<img src="docs/preview/followup-history.png" width="760" alt="卦历中的追问记录">

七术：六爻、大六壬、紫微斗数、小六壬、梅花易数、奇门遁甲、八字四柱均已开卷，各自有独立的盘面与断法：

<img src="docs/preview/six-methods-codex.png" width="760" alt="七术典籍页">

新手教学：研习阁里每术都配了一套六课的分步互动课程（共 42 课），从「是什么 / 适合问什么」到核心术语、盘面怎么看、跟一例实盘走一遍、常见误区与流派提醒、进阶路径与书单。每课末尾有「盘上练一练」互动演练（判定 / 排序 / 盘面定位三种题型）与两道课末自测，演练与自测全对才计为已读；进度与结业章存在本机浏览器。八字也已入学院卷（源流、年表、核心概念、典籍、图鉴与教学全内容）。教学入口有三处：七术卷目每行的「教学」按钮、学院每术头部的「新手教学 · 六课」、起盘页标题下的「新手教学」链接。教学课里附有**原典**：`data/lessonExtras.ts` 按课挂了七术共 18 条核对过原文的古籍引文（《周易·系辞》《黄金策·总断千金赋》《毕法赋》《烟波钓叟歌》《紫微斗数全书》《滴天髓》《梅花易数》与小六壬通行口诀，课页显示「原典引文」块，总览列表标「原典」签），六爻与梅花「跟一例实盘走」课另附 2 则古籍卦例（《左传·庄公二十二年》观之否·陈敬仲筮、《梅花易数》观梅占·泽火革之泽山咸）。

图鉴与卦象详情做了增厚：六十四卦每卦在弹层里新增「分域参考」（事业 / 感情 / 财运 / 应期，各按卦义归纳的传统取象，构建期缺条即报错）；六术图鉴 151 条各补一行「读法」，讲怎么用、结合什么看、易在哪误判。

美术资产为真实生成的水墨图（`public/art/`：首页山景 + 六爻/大六壬/梅花/奇门四术卷首，900×502 RGB JPEG 38–91KB，`scripts/compress-art.cjs` 压缩）。注意：01-02 起教学页不再显示卷首图、首页改为案头工作台后也不再铺山景，这些图作为素材保留；当前视觉是「云青 · 月华」色板 + 夜观星野（星点/星官连线/云带/远山/月相）与式盘、匾额、表文、符形、界格这套形制，仍不使用渐变堆叠、发光与 3D。

七术的真实模型四段解读：

<img src="docs/preview/daliuren-reading.png" width="520" alt="大六壬四段解读">
<img src="docs/preview/ziwei-reading.png" width="520" alt="紫微斗数四段解读">
<img src="docs/preview/xiaoliuren-reading.png" width="520" alt="小六壬四段解读">
<img src="docs/preview/meihua-reading.png" width="520" alt="梅花易数四段解读">
<img src="docs/preview/qimen-reading.png" width="520" alt="奇门遁甲四段解读">

> 截图里的解读是真实模型 `sensenova-6.8-flash` 跑出的四段解读；未配置模型时会走离线摘要，四段结构保留，只列盘面事实、不判吉凶。

解读只按盘面事实来，但写法不捆死（2027-01-02 改版）：提示词只保留一条硬边界——卦名、爻位、干支、六亲、六神、星曜、宫位、三传四课、神煞等盘面元素只能引用 facts 里实际有的，不能编造或改算；盘面之外的现实细节可结合常理推断，并与卦象依据分开讲。怎么讲（长短、语气、要不要给成数或日期）交给模型就事论事：信号弱、有分歧、看不太准可以照实说，不再强制“第一句必须给数字/必须给具体日期”，也不再扫描空话短语或禁用词。六爻盘的 facts 里仍带引擎算出的 `应期参考`（用神值日 / 冲 / 合 / 出空换算成天数），供模型参考取用。

模型：网页里直接选服务商、填 Key 与模型名，测试连通后保存；保存后立即热切换，不需要重启 API。网页保存的 Key 只留在服务端 `data/ai-settings.json`（0600），页面只显示末四位；未保存时可由环境变量提供。

<img src="docs/preview/model-settings-encrypted.png" width="760" alt="模型中心：当前炉火、服务商预置与 AES-GCM 标记">
<img src="docs/preview/model-settings-test.png" width="760" alt="模型连接测试成功">
<img src="docs/preview/model-settings-encrypted-bottom.png" width="760" alt="Key 表单与加密落盘守则">
<img src="docs/preview/model-settings-custom.png" width="760" alt="自定义 OpenAI 兼容接口">
<img src="docs/preview/model-settings-encrypted-mobile.png" width="330" alt="移动端模型中心">

早期纸本界面的未占态与逐爻生长：

<img src="docs/preview/home.png" width="720" alt="未占态">
<img src="docs/preview/partial.png" width="720" alt="逐爻生长">

一次摇卦的三枚铜钱动画（GIF 为慢放）：

<img src="docs/preview/toss.gif" width="720" alt="抛币动画">

完整盘面与四段解读示例：

<img src="docs/preview/result.png" width="720" alt="完整盘面 · 离线摘要">
<img src="docs/preview/result-ai-demo.png" width="720" alt="四段解读 · 本地 mock 模型">

> `result-ai-demo.png` 是本地 mock 模型跑通的流式四段演示，不代表具体模型的固定文风。

## 快速开始

### Docker Compose（推荐）

```
cp .env.example .env
# 改 .env 里的 APP_SECRET；模型可以先不填，启动后在网页里配
docker compose up --build
```

打开 <http://localhost:8080>。Nginx 托管前端，并把 `/api/` 反代到 API 容器；API 不单独暴露端口。SSE 已关闭代理缓冲，解读是逐字出现的。

首次启动后进左侧“模型”页：选一家预置服务商，粘贴 Key、确认模型名，点“测试连接”，再“保存并启用”。也可以继续用 `.env` 里的 `MINGYUN_AI_*`，网页配置优先。盘面与模型配置落在命名卷 `mingyun-data`，`docker compose down` 不会丢；`down -v` 会删卷。

只想跑离线排盘，不填任何模型配置即可。

> 如果 `docker compose build` 卡在 Docker Hub 的 TLS handshake timeout，在 `.env` 里把 `GO_IMAGE` / `ALPINE_IMAGE` / `NODE_IMAGE` / `NGINX_IMAGE` 换成可访问的镜像源（`.env.example` 里有 DaoCloud 示例），或先手动 `docker pull` 对应镜像并 `docker tag` 成默认名。Compose 已把四个基础镜像都做成了 build arg。

### 本地开发

需要 Go 1.25+、Node 22+。

```
# 终端 1：API（默认把 mingyun.db / ai-settings.json 写到 ./data）
cd apps/api
go run ./cmd/mingyun serve -addr :8080

# 终端 2：前端
cd apps/web
npm ci
npm run dev
```

Vite 默认把 `/api` 代理到 `http://localhost:8080`；需要换目标时：

```
VITE_API_TARGET=http://localhost:18080 npm run dev
```

### 打包 APP（Capacitor 套壳）

网页端默认全部请求同源路径 `/api/v1/...`，由 Nginx 反代到 API，不需要配置。
APP 里的页面来源固定是 `https://localhost`（`capacitor.config.ts` 的 `server.androidScheme: 'https'`），
没有同源反代，所以后端地址有两个来源，**装好之后在设置页填的优先**：

1. 设置页「接山门 · 后端地址」——存在手机本地，换后端不用重新出包，推荐；
2. 构建期 `VITE_API_BASE`——适合已经确定域名的正式包。

```
cd apps/web
npm run build              # 不设 VITE_API_BASE 也行，装好后在设置页填
npx cap sync android
```

后端要放行 APP 的来源，否则浏览器层的 CORS 检查会拦掉请求：

```
MINGYUN_CORS_ORIGINS=https://localhost
```

不设 `MINGYUN_CORS_ORIGINS` 时 API 不写任何 CORS 头，网页端行为与以前完全一致。

#### Android（已验证出包）

环境：JDK 21（需要 `jlink`，JetBrains Runtime 缺这个会导致 `JdkImageTransform` 失败）、
Android SDK Platform 35 + Build-Tools 35.0.0、Gradle 8.11.1、AGP 8.7.3。

```
cd apps/web
npm run build
npx cap sync android

cd android
# 签名信息走环境变量，密钥文件不进仓库
export MINGYUN_KEYSTORE=~/.mingyun-keys/mingyun-release.jks
export MINGYUN_KEYSTORE_PASSWORD=...
export MINGYUN_KEY_ALIAS=mingyun
export MINGYUN_KEY_PASSWORD=...
./gradlew assembleRelease   # → app/build/outputs/apk/release/app-release.apk
```

没配 `MINGYUN_KEYSTORE` 时 `assembleRelease` 会产出未签名包，`assembleDebug` 用调试签名。
国内网络把 `repo.maven.apache.org` / `dl.google.com` 换成阿里云镜像
（`maven.aliyun.com/repository/{google,public,gradle-plugin}`），Gradle 分发包走
`mirrors.cloud.tencent.com/gradle/`。

##### 发布密钥（务必备份）

正式包用的密钥放在仓库之外，**不要提交、不要丢**——同一个 `applicationId` 的升级包
必须用同一把密钥签名，否则用户无法覆盖安装，应用商店也会拒收。

密钥路径、别名与口令**只放在仓库外的密码管理器里，不要写进 README、脚本或提交记录**。
下面的路径与变量名只是示例，口令请用自己的：

```
%USERPROFILE%\.mingyun-keys\mingyun-release.jks   # PKCS12
alias: <你的别名>
storepass/keypass: <你的口令>
SHA-256: <用 keytool -list -v 查看并另行备份>
```

出包时这样指向它（PowerShell）：

```powershell
$env:MINGYUN_KEYSTORE="$env:USERPROFILE\.mingyun-keys\mingyun-release.jks"
$env:MINGYUN_KEYSTORE_PASSWORD="<你的口令>"
$env:MINGYUN_KEY_ALIAS="<你的别名>"
$env:MINGYUN_KEY_PASSWORD="<你的口令>"
cd apps/web/android; .\gradlew.bat assembleRelease
```

`release/` 下的成品包是 zipalign 后由 `apksigner` 签名的；若在没有 Gradle 环境时想重签
一个已有 APK，先剥掉旧的 `META-INF/*.{RSA,SF,MF}`，再 `zipalign -p -f 4` + `apksigner sign`。

首次上架前把上面这三项换成你自己生成的新密钥（`keytool -genkeypair -keystore ... -alias ... -validity 10950`），
并把它备份到仓库之外的安全位置。

#### iOS

`npx cap add ios` 需要 macOS + Xcode。iOS 的 WKWebView 会缓冲 `fetch()` 的响应体，
所以 `apps/web/src/api.ts` 在 iOS 原生环境下自动改用 `XMLHttpRequest` 的 `onprogress`
读流式解读，网页端与 Android 仍走 `fetch`。

### 只跑 API / 命令行

```
cd apps/api
go test ./...
go build -o ../bin/mingyun ./cmd/mingyun

# 排一张六爻盘（1 为背，自下而上六组）
../bin/mingyun paipan -summary -coins 111,110,100,000,111,100 -question "这次考试能否通过"

# 起一课大六壬（月将加时，question 用于后续解读）
../bin/mingyun paipan -summary -method daliuren -date 2026-11-27 -time 17:48 -lon 113.39 -question "这桩合作能否谈成"

# 排一张紫微命盘（公历生辰；农历加 -calendar lunar，闰月加 -leap-month）
../bin/mingyun paipan -summary -method ziwei -gender male -calendar solar -birth-date 1990-05-15 -birth-time 10:30 -lon 113.39

# 小六壬：农历月日时落六宫
../bin/mingyun paipan -summary -method xiaoliuren -date 2026-11-27 -time 10:30 -lon 113.39 -question "这次面试结果如何"

# 梅花：时间起卦，或 -numbers 3,4 报数起卦
../bin/mingyun paipan -summary -method meihua -date 2026-11-27 -time 10:30 -lon 113.39 -question "这次比赛能否进决赛"
../bin/mingyun paipan -summary -method meihua -numbers 3,4 -question "这次比赛能否进决赛"

# 奇门：时家转盘，按节气与符头起局
../bin/mingyun paipan -summary -method qimen -date 2026-11-27 -time 06:41 -lon 113.39 -question "这次考试走势如何"

# 查历法
../bin/mingyun calendar -date 2026-11-25 -time 14:30 -lon 113.39
```

> 紫微默认启用真太阳时。1990-05-15 10:30 按东经 113.39° 校正后是 09:07，因为当时中国实行夏令时（UTC+9）；这是历史时区的正确结果，不是算错。

## 模型中心

网页左侧导航第五项“模型”进入 `#/settings`，不再只能改部署文件。流程是：选服务商 → 填 Key 与模型名 → 测试连接 → 保存并启用。保存后 `httpapi.Server` 会热替换当前客户端，下一次解读立即使用新模型，不需要重启 API。

预置 10 家服务商（Base URL 已填好，模型名只是建议，可按控制台修改）：

| 区域 | 服务商 |
|---|---|
| 国内直连 | DeepSeek、通义千问、Kimi、智谱 GLM、商汤日日新、火山方舟 |
| 海外接口 | OpenAI、Gemini、OpenRouter |
| 本机与自建 | Ollama（容器内走 `host.docker.internal`） |
| 自定 | 任意 OpenAI 兼容接口的 Base URL（如 `https://api.example.com/v1`） |

Key 的处理：

- 网页保存的 Key 以 AES-256-GCM 密文写入服务端 `data/ai-settings.json`，文件权限 `0600`、目录 `0700`；页面只显示 `••••` 末四位，不把明文 Key 写进浏览器。环境变量提供的 Key 不落盘。
- 加密密钥优先从 `APP_SECRET` 派生；没有有效 `APP_SECRET` 时使用 `data/ai-settings.key` 本地密钥，两者都必须按密钥材料保管。
- 密文解不开（换了 `APP_SECRET` 或本地密钥）时模型页转为只读并说明原因，不会出现“保存成功、重启丢失”。
- 换 Base URL 不会沿用旧服务商的 Key；同一个地址只改模型名时可以留空 Key。
- 本地端点（`localhost` / `127.0.0.1` / `host.docker.internal`）允许不填 Key。
- “撤去网页配置”会删掉文件并回退到环境变量，不会把已经部署好的 Key 一起清掉。

### 备用线路：主模型失败自动换一条

模型页“三 · 备炉”可以再配一条独立接入，也可以在部署时用 `MINGYUN_AI_FALLBACK_*`。主线路遇到连接失败、超时、`408 / 429 / 5xx` 或上游流内报错时，服务端自动用备用线路把同一个请求重跑一次，只切一次，解读不中断；`401 / 403` 与其余 4xx 不切换（换线路也解决不了）。两条线路都失败才报错。

正文先缓冲、通过盘面事实校验后才下发，所以切换不会让页面上出现两条线路拼接的半截文字。切换成功后解读面板会显示“主线路（xxx）未能接通，本次已由备用线路 yyy 完成解读”，服务端日志保留两条线路的模型名与主线路原始错误。

<img src="docs/preview/model-settings-fallback.png" width="760" alt="三 · 备炉：备用线路现状与表单">
<img src="docs/preview/reading-fallback.png" width="760" alt="主线路 429 后由备用线路完成解读">

网页配置优先于环境变量。没有网页配置时，仍可用 `MINGYUN_AI_*` 作为兜底：

| 变量 | 说明 | 默认 |
|---|---|---|
| `APP_SECRET` | 至少 16 字节；盘面熵源与 Key 加密密钥的派生源 | `.env` 占位值 |
| `MINGYUN_DATA_DIR` | 数据目录；Docker 内为 `/data` | `data` |
| `MINGYUN_MODEL_SETTINGS` | `off / false / 0 / readonly` 时设置页只读 | `on` |
| `MINGYUN_AI_BASE_URL` | 例如 `https://api.deepseek.com/v1`、`http://host.docker.internal:11434/v1` | 空 |
| `MINGYUN_AI_API_KEY` | 本地模型可留空 | 空 |
| `MINGYUN_AI_MODEL` | 模型名，如 `deepseek-chat`、`qwen-plus` | 空 |
| `MINGYUN_AI_TIMEOUT` | 单次请求超时，Go duration（两条线路共用） | `90s` |
| `MINGYUN_AI_MAX_TOKENS` | 输出上限，最大 8192 | `1200` |
| `MINGYUN_AI_TEMPERATURE` | 0–2 | `0.5` |
| `MINGYUN_AI_FALLBACK_BASE_URL` | 备用线路地址；与 Key、模型名三项齐全才启用 | 空 |
| `MINGYUN_AI_FALLBACK_API_KEY` | 备用线路 Key | 空 |
| `MINGYUN_AI_FALLBACK_MODEL` | 备用线路模型名 | 空 |

`BASE_URL` 与 `MODEL` 同时非空才启用在线解读；否则走 `offline-rulebook@0.1` 离线摘要。

几个可直接用的环境变量组合：

```
# DeepSeek
MINGYUN_AI_BASE_URL=https://api.deepseek.com/v1
MINGYUN_AI_MODEL=deepseek-chat
MINGYUN_AI_API_KEY=sk-...

# 通义千问 DashScope 兼容模式
MINGYUN_AI_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
MINGYUN_AI_MODEL=qwen-plus

# 本地 Ollama（Docker 里访问宿主机）
MINGYUN_AI_BASE_URL=http://host.docker.internal:11434/v1
MINGYUN_AI_MODEL=qwen3:8b

# 商汤日日新 Token Plan（OpenAI 兼容）
MINGYUN_AI_BASE_URL=https://token.sensenova.cn/v1
MINGYUN_AI_MODEL=sensenova-6.8-flash
MINGYUN_AI_TEMPERATURE=0.3
```

Token Plan 的 `kimi-k3` / `glm-5.3` 在当前免费额度下容易触发 TPM/RPM 429；本项目实测用 `sensenova-6.8-flash` 跑通了解读与盘面校验，因此默认示例选它。

也可以直接调设置接口：

```
# 查看当前脱敏配置与服务商预置
curl -s localhost:8080/api/v1/settings/ai

# 保存自定义接口（地址 + 模型名 + Key）
curl -s -X PUT localhost:8080/api/v1/settings/ai \
  -H 'Content-Type: application/json' \
  -d '{"provider_id":"custom","base_url":"https://api.example.com/v1","model":"your-model","api_key":"sk-..."}'

# 用当前配置发一条最小请求
curl -s -X POST localhost:8080/api/v1/settings/ai/test \
  -H 'Content-Type: application/json' \
  -d '{"provider_id":"sensenova","model":"sensenova-6.8-flash"}'

# 撤去网页配置，回退环境变量
curl -s -X DELETE localhost:8080/api/v1/settings/ai
```

> 公开部署且配置了付费 Key 时，请给设置接口加 HTTPS、反代鉴权与限流；当前 API 没有账号体系。如果不想让网页改配置，设 `MINGYUN_MODEL_SETTINGS=off`。网页保存的 Key 以 AES-256-GCM 密文落盘，页面只回显末四位；但加密密钥与 `data/ai-settings.key` 本身仍在同一台机器上，拿到数据目录的人仍可能解密，生产环境请配合磁盘权限与备份加密。

## 解读是怎么做的

1. Go 引擎只产出 `facts`。六爻：问事类别、用神、卦名、宫位、世应、月建日辰、旬空、六爻纳甲六亲六神动静、动爻变爻、伏神；大六壬：月将、日干支、四课、三传、课体、十二天将、旬空与神煞；紫微：命身宫、五行局、十二宫主星与辅星、生年四化、大限、命宫三方四正；小六壬：农历月日时、三宫路径、落宫、六宫属性与近事窗口；梅花：起卦方式、本卦 / 互卦 / 变卦、动爻、体用与体用关系；奇门：阴阳遁与局数、节气与三元、四柱、旬首、值符值使、九宫星门神、空亡马星门迫与近事用神落宫；八字：四柱干支与十神藏干、纳音、十二长生、日主与五行分布、旺衰档位、格局、用神（扶抑 / 调候）、胎元命宫身宫、神煞、起运与大运表。AI 不排盘、不补星、不补爻、不改卦。
2. 六爻取用神由 `paipan/liuyao/yongshen.go` 的规则表决定，不看模型心情：考试父母、求财妻财、事业官鬼、感情男取妻财/女取官鬼、健康世爻、出行世爻、失物妻财、官司官鬼、家人按所指六亲、测姓自测取世爻/问他人取应爻。类别可由 `topic` 指定，未指定时按问题关键词分类；感情未标性别时并列两种取法并标 `待确认`，不硬取。测姓字谜只从真实姓氏候选取，生肖本身不能当姓。

![通用取用神事实](docs/preview/yongshen-facts.png)

3. 提示词按术数分流。`SystemPromptFor(method)` 给七术各自独立的角色与读法顺序，再拼接统一的 `sharedRules`（只依据盘面事实、常理推断与卦象分清、就事论事、敏感领域提醒、防注入）与 `outputContract`（建议四段：`盘面要点 / 断语 / 应期与走向 / 建议`，长短随信息量，不再强制字数、成数或日期）。`FactsText` 在末尾写明“盘面元素只以这里列出的为准，盘面之外的现实细节可按常理推断并与卦象依据分开讲”。2027-01-02 改版起不再列禁用词表或强制写法。
4. `POST /api/v1/charts/{id}/interpret` 用 SSE 返回 `meta / delta / usage / done / error`；前端用 `fetch` + `ReadableStream` 解析，逐字渲染。紫微与八字允许不填问题，服务端会补默认的“看整体格局”问题；大六壬、小六壬、奇门要求先写明所问之事。
5. 在线模型先完整生成，再由审计做**盘面事实**校验（只查写错或编造盘面元素，不再查段落标题、绝对化措辞或空话/拒答词）。六爻走卦名、爻位、六亲、六神、世应、动爻与用神校验；大六壬检查课体、三传与天将是否越界；紫微按“已知星曜 × 四化”确定性扫描；小六壬校验六宫名称；梅花用 64 卦名与八卦校验，防止说出本卦、互卦、变卦之外的卦；奇门校验九星、八门、八神、阴阳遁、三元、马星、空亡与门迫；八字校验干支对日主的十神标注、神煞越界、强弱档位矛盾、大运干支越界与日主写错。任一项不过先带着具体越界项重写一次，仍不过才整段拦截，不把写错盘面的内容流到浏览器。输出上限地板：六爻 4200 token，紫微 4800，八字 4800，大六壬 4000，奇门 4600，梅花 4000，小六壬 3200；仍受 8192 总上限约束。
6. 没有模型时，同一路由返回分术数的离线摘要：六爻按卦面、大六壬按课体三传、紫微按命身与十二宫、小六壬按三宫落点、梅花按本互变与体用、奇门按局数与九宫值符值使、八字按四柱旺衰格局用神与大运，四段结构保留，但明确不判吉凶、不推应期。
7. 追问走 `POST /api/v1/charts/{id}/messages`：不吃首轮四段格式，提示词改为“同一张盘内的追问”，仍注入完整 facts、首轮问题与最近对话；`AuditFollowup` 继续按原术数拦截编造内容。最多 6 轮；同一事项换角度、补背景、重复追问都继续答，只有换对象或换另一件事才提示另起一卦/课/盘。
8. 前端把追问写入 `ArchiveEntry.followups`，刷新后仍在卦历详情里；服务端盘面与对话记录已落 `data/mingyun.db`，重启后通常仍可直接追问；若盘面确实不存在，前端请求会带本地 `chart` 快照，服务端按 `chart.method` 从 payload 重建对应 facts 后再回答，七术均已覆盖。

```
curl -N -X POST "localhost:8080/api/v1/charts/{chart_id}/interpret" \
  -H 'Content-Type: application/json' \
  -d '{"question":"这次考试能否通过","style":"plain"}'
```

## API

响应统一信封 `{code, message, data, request_id, server_time}`，错误码见 `docs/05`。

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/v1/charts/liuyao/cast` | 六爻起卦：`mode=coin` 传 `coins` 六组三枚，或 `mode=manual` 传 `lines`；可选 `topic/gender` |
| POST | `/api/v1/charts/daliuren/cast` | 大六壬起课：`at/tz/lon/use_true_solar_time/day_boundary`，`question` 用于后续解读 |
| POST | `/api/v1/charts/ziwei/cast` | 紫微排盘：`gender/calendar_type/birth_date/birth_time/is_leap_month/leap_month_policy`，可选 `question` |
| POST | `/api/v1/charts/xiaoliuren/cast` | 小六壬起课：`at/tz/lon/use_true_solar_time/day_boundary`，`question` 用于后续解读 |
| POST | `/api/v1/charts/meihua/cast` | 梅花起卦：`mode=time`，或 `mode=numbers` 传 2–3 个正整数 `numbers` |
| POST | `/api/v1/charts/qimen/cast` | 奇门起局：`at/tz/lon/use_true_solar_time/day_boundary`，`question` 用于后续解读 |
| POST | `/api/v1/charts/bazi/cast` | 八字排盘：`gender/calendar_type/birth_date/birth_time/tz/lon/use_true_solar_time`（默认开真太阳时），可选 `question` |
| GET | `/api/v1/charts/{id}` | 完整盘面（含全部 facts） |
| GET | `/api/v1/charts?limit=10` | 盘面列表；可加 `method=liuyao|daliuren|ziwei|xiaoliuren|meihua|qimen` |
| GET | `/api/v1/meta/capabilities` | 术数能力清单 |
| GET | `/api/v1/meta/calendar` | 历法上下文 |
| GET | `/api/v1/settings/ai` | 当前模型配置（脱敏）+ 服务商预置 |
| PUT | `/api/v1/settings/ai` | 保存并热切换模型；Key 用 `*string` 区分“沿用/清空” |
| DELETE | `/api/v1/settings/ai` | 撤去网页配置，回退环境变量 |
| POST | `/api/v1/settings/ai/test` | 30 秒超时连接测试，返回延迟与预览 |
| POST | `/api/v1/charts/{id}/interpret` | SSE 首轮解读；紫微可不传问题，大六壬必须有问题 |
| POST | `/api/v1/charts/{id}/messages` | SSE 同盘追问：`message` + 最近 `history`；服务端内存无此盘时可带本地 `chart` 快照重建 facts |
| GET | `/api/v1/charts/{id}/messages` | 该盘在服务端保存的对话记录（首轮解读 + 追问），供换设备后还原 |

排一张六爻盘：

```
curl -s -X POST localhost:8080/api/v1/charts/liuyao/cast \
  -H 'Content-Type: application/json' \
  -d '{"mode":"coin","question":"这次考试能否通过"}'
```

大六壬与紫微：

```
curl -s -X POST localhost:8080/api/v1/charts/daliuren/cast \
  -H 'Content-Type: application/json' \
  -d '{"question":"这桩合作能否谈成","at":"2026-11-27T17:48:00+08:00","lon":113.39}'

curl -s -X POST localhost:8080/api/v1/charts/ziwei/cast \
  -H 'Content-Type: application/json' \
  -d '{"gender":"male","calendar_type":"solar","birth_date":"1990-05-15","birth_time":"10:30","lon":113.39}'
```

小六壬、梅花与奇门：

```
curl -s -X POST localhost:8080/api/v1/charts/xiaoliuren/cast \
  -H 'Content-Type: application/json' \
  -d '{"question":"这次面试结果如何","at":"2026-11-27T10:30:00+08:00","lon":113.39}'

curl -s -X POST localhost:8080/api/v1/charts/meihua/cast \
  -H 'Content-Type: application/json' \
  -d '{"question":"这次比赛能否进决赛","mode":"numbers","numbers":[3,4]}'

curl -s -X POST localhost:8080/api/v1/charts/qimen/cast \
  -H 'Content-Type: application/json' \
  -d '{"question":"这次考试走势如何","at":"2026-11-27T06:41:00+08:00","lon":113.39}'
```

服务端用 `crypto/rand` 摇卦时，六爻响应会带 `entropy.backs` 与 `entropy_proof`，可复核随机记录；前端一爻一摇时，六组背数由浏览器 CSPRNG 产生，提交后 Go 用同一规则复算，避免前端直接决定卦象。大六壬、紫微、小六壬、梅花、奇门、八字都是确定性排盘，不需要熵源。

## 目录

| 路径 | 说明 |
|---|---|
| `paipan/` | 排盘引擎，独立 Go module |
| `paipan/calendar/` | 七术共用历法 |
| `paipan/liuyao/` | 六爻装卦与排盘 |
| `paipan/daliuren/` | 大六壬起课、三传、天将与 facts |
| `paipan/ziwei/` | 紫微斗数定盘、星曜、四化与大限 |
| `paipan/xiaoliuren/` | 小六壬月日时起课与六宫 |
| `paipan/meihua/` | 梅花时间卦 / 报数卦、本互变与体用 |
| `paipan/qimen/` | 奇门时家转盘：定局、值符值使、九宫星门神 |
| `paipan/bazi/` | 八字四柱：立春换年、节换月、十神藏干、旺衰格局用神、大运起法 |
| `paipan/schema/` | Chart / Fact / Method 契约 |
| `apps/api/` | Go 服务：HTTP、熵源、AI、文件存储 |
| `apps/api/internal/ai/` | OpenAI 兼容客户端、服务商预置、模型配置存储、提示词、离线摘要 |
| `apps/api/internal/store/` | 盘面存储：SQLite（默认）+ 文件 `charts.json`（回退/迁移来源）+ 内存 |
| `apps/web/` | Vue 3 前端、Nginx 镜像 |
| `docs/` | 产品、架构、算法、API、AI、前端、部署、合规、路线图、模型中心 |

## 文档

先读 `docs/README.md`。重点：

- `docs/03-排盘算法规格.md`：历法与七术排盘规则
- `docs/liuyao-rulebook.md`：通用取用神规则表与未完成边界
- `docs/05-API接口契约.md`：信封、错误码、七术请求字段与 SSE
- `docs/06-AI解读与提示词工程.md`：四段输出、按术数分流的提示词与校验
- `docs/09-合规与风险.md`：公开部署的合规边界
- `docs/12-模型中心与数据持久化.md`：服务商预置、Key 脱敏、热切换、文件存储与备份

## 路线图

- M1：六爻排盘、API、前端、Docker、AI 解读（已完成）
- M2：六爻全链路、模型中心、SQLite 持久化、解读缓存与按天额度（已完成）；Postgres、账号体系、分享页
- M3：大六壬（基础链路已提前落地，九宗门核对集与流派开关 UI 待补）
- M4：紫微斗数（基础链路已提前落地，辅星/流年与 ≥200 例对齐待补）
- M4.5：小六壬、梅花、奇门（基础链路已提前落地；奇门格局、十干克应与用神体系待补）
- M5：账号商业化、管理后台、审计日志
- M6：开源发布 v1.0
- v1.1 候选：古籍 RAG、流年报告、评测集

## 许可

MIT，详见 `LICENSE`。

本项目仅供传统文化学习、研究与娱乐使用，不构成医疗、投资、法律或婚姻决策建议。公开部署时，运营者需自行承担所在地区的合规义务，详见 `docs/09-合规与风险.md`。
