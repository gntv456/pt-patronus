# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The PTPatronus Authors

#Requires -Version 5.1
<#
.SYNOPSIS
    PTPatronus 鸿蒙（ohos/HarmonyOS）构建脚本。

.DESCRIPTION
    一次鸿蒙构建 = 切换 → vendor → 构建 → 无条件复原：

    1. 依赖切换：pubspec_overrides.ohos.yaml → pubspec_overrides.yaml
       （pub 官方机制，鸿蒙专用 CPF-Flutter 插件分支只在此刻生效；
       该文件只允许 dependency_overrides 字段）。
    2. file_picker 切换（两处）：
       a. 实现文件：file_picker_ohos_impl.dart 的内容临时替换
          file_picker_default.dart（两文件实现类同名 PlatformFilePickerImpl，
          门面与业务代码零改动）。
       b. 专用依赖：file_picker_ohos 追加进主 pubspec.yaml 的 dependencies 段
          （pubspec_overrides.yaml 不支持新增依赖，见上）。
    3. flutter pub get（ohos SDK 解析出 9 个 ohos 插件）。
    4. vendor（scripts/vendor_ohos_plugins.ps1）：把每个插件的 ohos/ 目录
       从 pub 缓存复制到 mobile/ohos/plugins/<name>/ohos——hvigor 6.x 的
       ArkTS 编译器无法为项目根之外的源码生成 OhmUrl（踩坑 #9），
       配合 ohos fork TS 插件里的 vendored 重定向与 ohos/build-profile.json5
       里手工声明的插件 modules（见 docs/鸿蒙端完善.md §4）。
    5. 用 ohos fork Flutter SDK（默认 D:\SDK\flutter_ohos_341）构建 HAP。
    6. 复原 1、2（finally 保证，中断/失败也不留脏工作区）。
       ohos/plugins/ 与 .flutter-plugins-dependencies 的 vendored 改写保留
       （构建产物，gitignore 排除；下次构建的 vendor 步骤会刷新）。

    产物：mobile/ohos/entry/build/default/outputs/default/entry-default-unsigned.hap
    签名：见 mobile/ohos/signing/sign-official-hap.ps1（构建后单独执行）。

.PARAMETER FlutterSdk
    ohos fork Flutter SDK 路径（其 bin 目录的父目录）。默认 D:\SDK\flutter_ohos_341。

.PARAMETER SkipPubGet
    跳过 flutter pub get（调试用，默认每次都取依赖确保 overrides 生效）。

.EXAMPLE
    powershell -ExecutionPolicy Bypass -File scripts\build_ohos.ps1
#>
param(
    [string]$FlutterSdk = 'D:\SDK\flutter_ohos_341',
    # HOS_SDK_HOME / DEVECO_SDK_HOME：fork 工具链定位 HarmonyOS SDK。
    # 优先级：flutter 全局 config ohos-sdk > DEVECO_SDK_HOME > HOS_SDK_HOME。
    # 目录要求（ohos_sdk.dart initSdkVersionMap）：一级子目录含 sdk-pkg.json
    # （apiVersion=数字）。当前用 DevEco 6.1.1(API 24)：D:\SDK\harmonyos-sdk\
    # HarmonyOS-6.1.1（目录名必须等于 sdk-pkg.json 的 data.path，hvigor 6 的
    # HosLocalComponentLoader 以此校验位置）。API 18 不可用：引擎 har 引用
    # GlobalWindowMode/isCapsLockOn 等新 API（踩坑 #10）。
    # 注意：sdk-pkg.json 带 UTF-8 BOM 会令 JSON5 解析失败（华为包常见坑）。
    [string]$HosSdkHome = 'D:\SDK\harmonyos-sdk',
    # ohpm（鸿蒙包管理器，hvigor 装依赖用）所在 bin 目录；需含 ohpm.bat。
    [string]$OhpmBin = 'D:\SDK\ohos-commandline\oh-command-line-tools\ohpm\bin',
    # chewie ohos fork 本地 sparse checkout 路径（远端分支 LFS 断链只能本机 vendor，
    # 详见 pubspec_overrides.ohos.yaml 注释）。原为写死在 overrides 里的 D:/SDK/chewie_ohos，
    # 现由本参数/env 注入——换机器不再需要手改仓库文件（巴士因子审计项）。
    [string]$ChewieOhosPath = "$env:PTP_CHEWIE_OHOS_PATH",
    [switch]$SkipPubGet
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$RepoRoot = Split-Path -Parent $PSScriptRoot
$MobileDir = Join-Path $RepoRoot 'mobile'
$OverridesSrc = Join-Path $MobileDir 'pubspec_overrides.ohos.yaml'
$OverridesDst = Join-Path $MobileDir 'pubspec_overrides.yaml'
$Pubspec = Join-Path $MobileDir 'pubspec.yaml'
$PubspecBackup = "$Pubspec.bak"
$FpDefault = Join-Path $MobileDir 'lib\core\platform\file_picker_default.dart'
$FpOhos = Join-Path $MobileDir 'lib\core\platform\file_picker_ohos_impl.dart'
$FpBackup = "$FpDefault.bak"

# pubspec_overrides.yaml 不支持 dependencies 字段，鸿蒙专用新增依赖
# （file_picker_ohos）以锚点注释方式追加进主 pubspec.yaml 的 dependencies
# 段内（dev_dependencies: 行之前的空行处，保持 2 空格缩进同层），构建后整段移除。
$OhosDepsMarker = '# OHOS-ONLY-DEPS:begin（scripts/build_ohos.ps1 构建期追加，勿手编）'
$OhosDepsBlock = @"
  $OhosDepsMarker
  file_picker_ohos:
    git:
      url: https://gitcode.com/CPF-Flutter/fluttertpc_file_picker.git
      ref: br_v10.3.8_ohos
  # OHOS-ONLY-DEPS:end
"@

function Assert-Path([string]$Path, [string]$What) {
    if (-not (Test-Path -LiteralPath $Path)) {
        throw "缺少 $What：$Path（详见 docs/鸿蒙端完善.md）"
    }
}

Assert-Path $FlutterSdk 'ohos fork Flutter SDK（-FlutterSdk 指定）'
Assert-Path (Join-Path $FlutterSdk 'bin\flutter.bat') 'ohos fork flutter.bat'
Assert-Path $HosSdkHome 'HarmonyOS SDK（-HosSdkHome 指定，需含 <版本>/sdk-pkg.json）'
Assert-Path $OhpmBin 'ohpm bin 目录（-OhpmBin 指定，需含 ohpm.bat）'
Assert-Path (Join-Path $OhpmBin 'ohpm.bat') 'ohpm.bat'
Assert-Path $OverridesSrc '鸿蒙依赖覆盖文件'
Assert-Path $FpOhos '鸿蒙 file_picker 实现'

$FlutterBat = Join-Path $FlutterSdk 'bin\flutter.bat'
$restored = $false

# 建一个插件 junction，失败返回 $false 而不抛异常。
# 为什么需要它：ohos fork 工具用真 symlink 建 windows 插件链接，普通会话无
# SeCreateSymbolicLinkPrivilege 时 ERROR_ACCESS_DENIED；junction 不需要该特权，因此做兜底。
# 目标已存在（含 pub get 失败时留下的断链/空目录）时先清掉再建，
# 否则 New-Item 会报 "cannot be removed because it is not empty" / "Could not find a part of the path"。
function New-PluginJunction([string]$Path, [string]$Target) {
    try {
        if (Test-Path -LiteralPath $Path) {
            $item = Get-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
            if ($item -and $item.LinkType) {
                [System.IO.Directory]::Delete($Path, $false)
            } elseif ($item) {
                [System.IO.Directory]::Delete($Path, $true)
            }
        }
    } catch {
        Write-Warning "[链接] 清理旧链接失败 $Path：$($_.Exception.Message)"
        return $false
    }
    # Access denied 很容易是「刚退出的 pub get 子进程还没释放目录句柄」，
    # 而不是真的没权限（本机手动建同一个 junction 立刻成功）。
    # 因此对这种瞬态错误短重试；真没权限时三次后自然转向下面的 mklink/拷贝。
    for ($attempt = 1; $attempt -le 3; $attempt++) {
        try {
            New-Item -ItemType Junction -Path $Path -Value $Target -ErrorAction Stop | Out-Null
            return $true
        } catch {
            if ($attempt -eq 3) {
                Write-Warning "[链接] New-Item junction 失败（$Path）：$($_.Exception.Message)，改用 mklink /J"
            } else {
                Start-Sleep -Milliseconds 800
            }
        }
    }
    # 不同实现对同一目标的容忍度不一样（实测 New-Item 报错而 mklink 成功），
    # 因此两条路都试；都不行时退化为目录拷贝（不需特权、不依赖重分析点）。
    $mk = & cmd /c mklink /J "`"$Path`"" "`"$Target`"" 2>&1
    if ($LASTEXITCODE -eq 0) { return $true }
    Write-Warning "[链接] mklink /J 失败（$Path）：$($mk -join ' ')，退化为目录拷贝"
    try {
        New-Item -ItemType Directory -Force -Path $Path | Out-Null
        & robocopy $Target $Path /E /NFL /NDL /NJH /NJS /R:1 /W:1 | Out-Null
        # robocopy 0-7 为成功（含有差异/副本），>=8 才是真失败。
        if ($LASTEXITCODE -lt 8) { return $true }
        Write-Warning "[链接] 目录拷贝也失败（$Path），robocopy=$LASTEXITCODE"
    } catch {
        Write-Warning "[链接] 目录拷贝异常（$Path）：$($_.Exception.Message)"
    }
    return $false
}

function Restore-BuildSwitches {
    if ($restored) { return }
    $restored = $true
    if (Test-Path -LiteralPath $FpBackup) {
        Move-Item -LiteralPath $FpBackup -Destination $FpDefault -Force
        Write-Host '[复原] file_picker_default.dart'
    }
    if (Test-Path -LiteralPath $PubspecBackup) {
        Move-Item -LiteralPath $PubspecBackup -Destination $Pubspec -Force
        Write-Host '[复原] pubspec.yaml'
    }
    if (Test-Path -LiteralPath $OverridesDst) {
        Remove-Item -LiteralPath $OverridesDst -Force
        Write-Host '[复原] pubspec_overrides.yaml（已删除）'
    }
}

function Add-OhosDeps {
    # 锚定 "dev_dependencies:" 行，把鸿蒙专用依赖块（2 空格缩进，与
    # dependencies 段同层）插到它前面的空行之后——dependencies 与
    # dev_dependencies 是同级 key，块内容缩进 2 格即归属 dependencies。
    # 读写字节细节：UTF-8 显式解码→按行拆分→插块→原行尾回写，全程
    # UTF-8 无 BOM；不用 Get-Content/WriteAllLines（默认编码/行尾会被
    # 改写，pub 的 YAML 解析器对 BOM 敏感）。
    $text = [System.IO.File]::ReadAllText($Pubspec, [System.Text.UTF8Encoding]::new($false))
    $eol = if ($text -match "`r`n") { "`r`n" } else { "`n" }
    $lines = [System.Collections.Generic.List[string]]($text -split "`r?`n", -1)
    $anchor = $lines.IndexOf('dev_dependencies:')
    if ($anchor -lt 0) { throw 'pubspec.yaml 中找不到 dev_dependencies: 锚点' }
    Copy-Item -LiteralPath $Pubspec -Destination $PubspecBackup -Force
    $block = [string[]]($OhosDepsBlock -split "`r?`n")
    # 插入点：dev_dependencies 前若紧邻空行，插到空行之前（保持段间空行）
    $insertAt = $anchor
    if ($insertAt -gt 0 -and $lines[$insertAt - 1] -eq '') { $insertAt-- }
    $lines.InsertRange($insertAt, $block)
    $out = ($lines -join $eol)
    [System.IO.File]::WriteAllText($Pubspec, $out, [System.Text.UTF8Encoding]::new($false))
}

try {
    # ---- 切换：依赖 overrides + file_picker 实现/依赖 ----
    # chewie 本地路径注入：把 overrides 里的写死路径替换为 -ChewieOhosPath（缺省
    # 沿用原 D:/SDK/chewie_ohos）。写入临时副本而非原地改（构建后删除的是副本）。
    if (-not $ChewieOhosPath) { $ChewieOhosPath = 'D:/SDK/chewie_ohos' }
    $ChewieOhosPath = $ChewieOhosPath.Replace('\', '/')
    if (-not (Test-Path -LiteralPath $ChewieOhosPath)) {
        throw "chewie ohos 本地 checkout 不存在：$ChewieOhosPath（用 -ChewieOhosPath 或环境变量 PTP_CHEWIE_OHOS_PATH 指定，构建方法见 pubspec_overrides.ohos.yaml 注释）"
    }
    $OverridesText = [System.IO.File]::ReadAllText($OverridesSrc, [System.Text.UTF8Encoding]::new($false))
    $OverridesText = $OverridesText.Replace('D:/SDK/chewie_ohos', $ChewieOhosPath)
    [System.IO.File]::WriteAllText($OverridesDst, $OverridesText, [System.Text.UTF8Encoding]::new($false))
    Write-Host "[切换] pubspec_overrides.yaml ← pubspec_overrides.ohos.yaml（chewie → $ChewieOhosPath）"

    Copy-Item -LiteralPath $FpDefault -Destination $FpBackup -Force
    Copy-Item -LiteralPath $FpOhos -Destination $FpDefault -Force
    Write-Host '[切换] file_picker_default.dart ← file_picker_ohos_impl.dart（原实现存 .bak）'

    Add-OhosDeps
    Write-Host '[切换] pubspec.yaml += file_picker_ohos（原文件存 .bak）'

    # ---- pub get 前预置插件骨架 ----
    # ohos fork SDK 的 pub get 收尾 injectPlugins 会读 ohosBuildData，遍历
    # .flutter-plugins-dependencies 的 ohos 插件并 resolveSymbolicLinksSync——
    # vendor 在 pub get 之后才跑，全新 checkout（CI）plugins/ 为空即炸
    # "Cannot resolve symbolic links ... plugins/<name>/ohos"。本地从没炸是
    # 因为 plugins/ 有上次构建残留。此处按 build-profile.json5 已手工声明的
    # modules 预创建骨架目录 + 最小 module.json5（vendor 随后 robocopy 覆盖
    # 为真实文件；骨架里 name 与真实 module.json5 一致，避免解析期名字漂移）。
    $PluginsDir = Join-Path $MobileDir ('ohos' + [char]92 + 'plugins')
    $BuildProfilePath = Join-Path $MobileDir ('ohos' + [char]92 + 'build-profile.json5')
    $bpText = [System.IO.File]::ReadAllText($BuildProfilePath, [System.Text.UTF8Encoding]::new($false))
    $bpModules = [regex]::Matches(
        $bpText,
        '"name"\s*:\s*"([^"]+)"\s*,\s*"srcPath"\s*:\s*"\./plugins/([^"]+)/ohos"')
    foreach ($m in $bpModules) {
        $name = $m.Groups[1].Value
        $dst = Join-Path $PluginsDir ($name + [char]92 + 'ohos' + [char]92 + 'src' + [char]92 + 'main')
        New-Item -ItemType Directory -Force -Path $dst | Out-Null
        $mj = Join-Path $dst 'module.json5'
        if (-not (Test-Path -LiteralPath $mj)) {
            [System.IO.File]::WriteAllText($mj,
                "{`n  `"module`": {`n    `"name`": `"$name`",`n    `"type`": `"har`",`n    `"mainElement`": `"default`"`n  }`n}`n",
                [System.Text.UTF8Encoding]::new($false))
            Write-Host "[骨架] plugins/$name/ohos（pub get 前预置，vendor 覆盖）"
        }
    }

    Push-Location $MobileDir
    try {
        # 依赖解析放在切换之后：pubspec_overrides.yaml 与追加依赖必须已就位。
        # ohos fork SDK 与官方 SDK 的 pub 缓存共享，pub get 会把 lockfile
        # 切到 git 源；复原后下一次官方构建的 pub get 会自动切回，属预期。
        # 注意：不直接 `& $FlutterBat ... 2>&1 | 管道` —— Windows PowerShell
        # 5.1 把原 stderr 行包装成 ErrorRecord 顺管道传递时，flutter 工具
        # 的进度输出会触发 "Unhandled exception"（实测复现）；改用 cmd /c
        # 在子进程内合并输出、整体字符串数组返回，稳定。
        if (-not $SkipPubGet) {
            Write-Host '[构建] flutter pub get（ohos 依赖）'
            $pubOut = & cmd /c "`"$FlutterBat`" pub get 2>&1"
            if ($LASTEXITCODE -ne 0) {
                # 首次失败的原始输出必须留在日志里：上一版只打「重试（junction 兜底）」，
                # CI 上 junction 也失败时日志里完全看不到 pub get 为什么失败，只能猜。
                Write-Host "[诊断] pub get 首次失败（exit=$LASTEXITCODE），末 30 行："
                $pubOut | Select-Object -Last 30 | ForEach-Object { Write-Host "  $_" }
                # ohos fork 旧工具在 windows/.plugin_symlinks 用真 symlink（无权限即
                # ERROR_ACCESS_DENIED）。依赖已解析完；给全部 windows 插件建 junction
                # 兜底后重试（链接已存在时工具跳过创建，实测存活）。
                $linksDir = Join-Path $MobileDir ('windows' + [char]92 + 'flutter' + [char]92 + 'ephemeral' + [char]92 + '.plugin_symlinks')
                New-Item -ItemType Directory -Force -Path $linksDir | Out-Null
                $pj = Join-Path $MobileDir '.flutter-plugins-dependencies'
                $pjObj = $null
                if (Test-Path -LiteralPath $pj) { try { $pjObj = Get-Content -LiteralPath $pj -Raw | ConvertFrom-Json } catch {} }
                $names = @(); if ($pjObj) { $names = @($pjObj.plugins.windows | ForEach-Object { $_.name }) }
                $cache = Join-Path $env:LOCALAPPDATA ('Pub' + [char]92 + 'Cache' + [char]92 + 'hosted' + [char]92 + 'pub.dev')
                foreach ($pkg in $names) {
                    $dst = Join-Path $linksDir $pkg
                    if (Test-Path -LiteralPath $dst) { continue }
                    $src = $null
                    if ($pjObj) { $src = (@($pjObj.plugins.windows) | Where-Object { $_.name -eq $pkg } | Select-Object -First 1).path }
                    if (-not $src -or -not (Test-Path -LiteralPath $src)) {
                        $src = (Get-ChildItem -LiteralPath $cache -Directory -Filter ($pkg + '-*') | Sort-Object Name -Descending | Select-Object -First 1).FullName
                    }
                    if ($src -and -not (Test-Path -LiteralPath $src)) {
                        # 目标不存在（pub get 失败时 git 源包可能根本没拉下来）就不要建链接：
                        # 建到不存在目标的 junction 会留下断链，反而让重试更糟。
                        Write-Warning "[链接] 跳过 $pkg：目标不存在（$src）"
                    } elseif ($src) {
                        # 单个链接失败不能终止整个构建：上一版 CI 就是第一个
                        # junction 报 Access denied 后直接把脚本炸掉，连 pub get 重试都没跑到。
                        if (New-PluginJunction -Path $dst -Target $src) {
                            Write-Host "[链接] junction $pkg（symlink 权限兜底）"
                        }
                    }
                }
                Write-Host '[构建] flutter pub get 重试（junction 兜底）'
                $pubOut = & cmd /c "`"$FlutterBat`" pub get 2>&1"
                if ($LASTEXITCODE -ne 0) { throw "pub get 失败：`n$($pubOut -join "`n")" }
            }
        }

        # vendor：pub 缓存里的插件 ohos/ 复制进项目 + 重写插件路径。
        # 必须在 pub get 之后（生成 .flutter-plugins-dependencies）、build 之前。
        # 注意：vendor 脚本内部用 robocopy（成功码 0-7），它的非零退出码会
        # 污染 $LASTEXITCODE；此处用 $?（脚本是否正常返回）判定，并在进入
        # 下一步前清零，避免干扰后续 flutter 命令的退出码判断。
        Write-Host '[vendor] 复制 ohos 插件到 mobile/ohos/plugins/'
        $vendorScript = Join-Path $PSScriptRoot 'vendor_ohos_plugins.ps1'
        $vendorOk = & $vendorScript -MobileDir $MobileDir
        if (-not $?) { throw 'vendor 步骤失败' }
        $global:LASTEXITCODE = 0

        Write-Host '[构建] flutter build hap --release'
        # 三路 SDK 定位保持一致（config > DEVECO_SDK_HOME > HOS_SDK_HOME），
        # 且 ohpm/hvigor 需在 PATH（hvigorw 装依赖时调用 ohpm）。
        $env:HOS_SDK_HOME = $HosSdkHome
        $env:DEVECO_SDK_HOME = $HosSdkHome
        # ohpm --no-link wrapper 前置：普通用户会话无 symlink 权限时，ohpm install
        # 的链接安装（.ohpm/.ohpm+... → plugins/*/ohos/oh_modules）会 EPERM 失败；
        # wrapper 给所有 install 调用追加 --no-link（真拷贝），体积换可构建。
        $ohpmWrapper = Join-Path $PSScriptRoot ('ohpm-nolink-wrapper' + [char]92 + 'ohpm.cmd')
        if (Test-Path -LiteralPath $ohpmWrapper) {
            # wrapper 目录必须在真 ohpm bin 之前：flutter 工具按 PATH 查 'ohpm'
            # （命中 .bat/.cmd），前置真 bin 会让它绕过 wrapper。
            $env:PATH = "$(Split-Path -Parent $ohpmWrapper);$OhpmBin;$env:PATH"
            # hvigor-ohos-plugin 用 env ohpmBin 定位 ohpm（process.env.ohpmBin||'ohpm'），
            # 指到 wrapper 绝对路径，内部 install 一律 --no-link（绕开 symlink EPERM）。
            $env:ohpmBin = $ohpmWrapper
        } else {
            $env:PATH = "$OhpmBin;$env:PATH"
        }
        $configOut = & cmd /c "`"$FlutterBat`" config --ohos-sdk $HosSdkHome 2>&1"
        $buildStart = Get-Date
        $buildOut = & cmd /c "`"$FlutterBat`" build hap --release 2>&1"
        $buildExit = $LASTEXITCODE
        if ($buildExit -ne 0) {
            # ohos fork 旧版工具在 windows/.plugin_symlinks 用真 symlink，普通用户
            # 无 SeCreateSymbolicLinkPrivilege 会 ERROR_ACCESS_DENIED（pub get 与
            # build hap 内部的 regenerate 都会触发）。兜底：给 plugins JSON 里
            # windows 段全部插件预创建 junction（链接已存在时工具跳过创建），
            # 然后重试一次 build hap。
            $linksDir = Join-Path $MobileDir ('windows' + [char]92 + 'flutter' + [char]92 + 'ephemeral' + [char]92 + '.plugin_symlinks')
            New-Item -ItemType Directory -Force -Path $linksDir | Out-Null
            $pluginsJsonPath = Join-Path $MobileDir '.flutter-plugins-dependencies'
            $pluginsJson = $null
            if (Test-Path -LiteralPath $pluginsJsonPath) {
                try { $pluginsJson = Get-Content -LiteralPath $pluginsJsonPath -Raw | ConvertFrom-Json } catch {}
            }
            $winPlugins = @()
            if ($pluginsJson) { $winPlugins = @($pluginsJson.plugins.windows | ForEach-Object { $_.name }) }
            if ($winPlugins.Count -eq 0) { $winPlugins = @('file_picker') }
            $cache = Join-Path $env:LOCALAPPDATA ('Pub' + [char]92 + 'Cache' + [char]92 + 'hosted' + [char]92 + 'pub.dev')
            foreach ($pkg in $winPlugins) {
                $dst = Join-Path $linksDir $pkg
                if (Test-Path -LiteralPath $dst) { continue }
                $src = $null
                if ($pluginsJson) {
                    $src = (@($pluginsJson.plugins.windows) | Where-Object { $_.name -eq $pkg } |
                        Select-Object -First 1).path
                }
                if (-not $src -or -not (Test-Path -LiteralPath $src)) {
                    $src = (Get-ChildItem -LiteralPath $cache -Directory -Filter ($pkg + '-*') |
                        Sort-Object Name -Descending | Select-Object -First 1).FullName
                }
                if ($src -and (Test-Path -LiteralPath $src)) {
                    if (New-PluginJunction -Path $dst -Target $src) {
                        Write-Host "[链接] junction $pkg -> $src（symlink 权限兜底）"
                    }
                }
            }
            Write-Host '[构建] flutter build hap 重试（junction 兜底）'
            $buildStart = Get-Date
            $buildOut = & cmd /c "`"$FlutterBat`" build hap --release 2>&1"
            $buildExit = $LASTEXITCODE
        }

        # 判定标准：退出码不可信（flutter.bat 经 cmd /c 包装后退出码偶发误报 1，
        # 实测 HAP 已产出），但「HAP 时间戳新鲜」也不可信：增量构建无变更时
        # hvigor 直接跳过重写 HAP，时间戳停在上次（实测复现：构建 16.3s 成功但被误判为失败）。
        # 可靠信号是「产物存在 + 输出无 hvigor/ohpm 错误标记」；新鲜度仅用于提示是否复用了旧产物。
        $hap = Join-Path $MobileDir 'ohos\entry\build\default\outputs\default\entry-default-unsigned.hap'
        $hapExists = Test-Path -LiteralPath $hap
        $buildText = $buildOut -join "`n"
        $buildHadError = $buildText -match 'hvigor ERROR|ohpm ERROR|BUILD FAILED'
        if (-not $hapExists -or $buildHadError) {
            throw "build hap 失败（exit=$buildExit，HAP 存在=$hapExists，错误标记=$buildHadError）：`n$($buildOut | Select-Object -Last 30 | Out-String)"
        }
        if ((Get-Item -LiteralPath $hap).LastWriteTime -lt $buildStart.AddSeconds(-5)) {
            Write-Host '[提示] 本次无源码变更，hvigor 未重写 HAP，复用上次产物'
        }
        $buildOut | Select-Object -Last 5 | ForEach-Object { Write-Host "  $_" }

        Write-Host "[完成] 未签名 HAP：$hap" -ForegroundColor Green
        Write-Host '       下一步签名：mobile/ohos/signing/sign-official-hap.ps1'
    }
    finally {
        Pop-Location
    }
}
finally {
    Restore-BuildSwitches
    Write-Host '[复原] 工作区已还原为官方 SDK 状态（pubspec.lock 的 git 源残留会在下次 pub get 自动切回）'
}
