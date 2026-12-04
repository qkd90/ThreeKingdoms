#Requires -Version 5.1
param([string]$ZspaceCli)

$ErrorActionPreference = 'Stop'
$nasDocker = 'R:\sata15-15768909468\docker'
$projectId = 'jiangguang'
$gameService = {
    $_.ComposeProject -ceq $projectId -and $_.Labels.'com.docker.compose.service' -ceq 'jiangguan' -and
        $_.Labels.'com.docker.compose.oneoff' -ne 'True'
}
$dataVolume = "${projectId}_jiangguan-data"
$nasFileDir = '/sata15/my/data/docker'
$nasHostDir = '/tmp/zfsv3/sata15/15768909468/data/docker'
$composeRelativePath = 'jiangguan-duel/docker-compose.yml'
$nasCompose = Join-Path $nasDocker $composeRelativePath
$nasComposeFile = "$nasFileDir/$composeRelativePath"
$dist = Join-Path (Split-Path -Parent $PSScriptRoot) 'dist'
$windowsTar = Join-Path $env:SystemRoot 'System32\tar.exe'

if (-not $ZspaceCli) {
    $ZspaceCli = Join-Path $env:LOCALAPPDATA 'JiangguanDeploy\bin\zspace.exe'
    if (-not (Test-Path -LiteralPath $ZspaceCli -PathType Leaf)) {
        $ZspaceCli = 'zspace.exe'
    }
}
$ZspaceCli = (Get-Command $ZspaceCli -CommandType Application).Source
$zspaceMcp = Join-Path (Split-Path -Parent $ZspaceCli) 'zspace-mcp.exe'
if (-not (Test-Path -LiteralPath $zspaceMcp -PathType Leaf)) {
    throw "请把同版本的 zspace-mcp.exe 放在 zspace.exe 旁边 $zspaceMcp"
}

function Invoke-Zspace {
    $output = & $ZspaceCli @args --json
    if ($LASTEXITCODE -ne 0) {
        throw "极空间命令失败（退出码 $LASTEXITCODE） $($args[0..1] -join ' ')"
    }
    if ($output) {
        foreach ($item in (ConvertFrom-Json -InputObject ($output -join "`n"))) { $item }
    }
}

function Get-NasDocker([ValidateSet('projects', 'ps', 'images')][string]$Query) {
    # v0.1.5 的 MCP 直接读取极空间 Docker 状态，返回结构化容器和镜像数据。
    $request = @{ jsonrpc = '2.0'; id = 1; method = 'tools/call'; params = @{ name = "zspace_docker_$Query"; arguments = @{} } } |
        ConvertTo-Json -Depth 4 -Compress
    $startInfo = [Diagnostics.ProcessStartInfo]::new($zspaceMcp)
    $startInfo.UseShellExecute = $false
    $startInfo.CreateNoWindow = $true
    $startInfo.RedirectStandardInput = $true
    $startInfo.RedirectStandardOutput = $true
    $startInfo.StandardOutputEncoding = [Text.Encoding]::UTF8
    $process = [Diagnostics.Process]::Start($startInfo)
    try {
        $process.StandardInput.Write("Content-Length: $($request.Length)`r`n`r`n$request")
        $process.StandardInput.Close()
        $read = $process.StandardOutput.ReadToEndAsync()
        if (-not $process.WaitForExit(15000)) {
            $process.Kill()
            throw "读取极空间 Docker 状态超时 $Query"
        }
        $frame = $read.GetAwaiter().GetResult() -split '\r?\n\r?\n', 2
        if ($process.ExitCode -ne 0 -or $frame.Count -ne 2) { throw "无法读取极空间 Docker 状态 $Query" }
        $response = ConvertFrom-Json -InputObject $frame[1]
        if ($response.error -or $response.result.isError) { throw "极空间查询失败 $Query $($response.result.content.text)" }
        foreach ($item in (ConvertFrom-Json -InputObject $response.result.content[0].text)) { $item }
    } finally {
        $process.Dispose()
    }
}

function Set-NasCompose([string]$Content) {
    [IO.File]::WriteAllText($nasCompose, $Content, [Text.UTF8Encoding]::new($false))
    # 挂载盘有写缓存，用极空间文件接口回读后再重建容器。
    $checkFile = [IO.Path]::GetTempFileName()
    try {
        $deadline = [DateTime]::UtcNow.AddSeconds(40)
        do {
            Invoke-Zspace down $nasComposeFile $checkFile | Out-Null
            if ([IO.File]::ReadAllText($checkFile) -ceq $Content) { return }
            Start-Sleep -Seconds 2
        } while ([DateTime]::UtcNow -lt $deadline)
        throw '极空间上的 Compose 文件未同步到预期内容'
    } finally {
        Remove-Item -LiteralPath $checkFile
    }
}

function Wait-NasContainer([string]$ImageId, [string]$Name) {
    $startRequested = $false
    $startError = ''
    $deadline = [DateTime]::UtcNow.AddSeconds(100)
    do {
        $container = Get-NasDocker ps | Where-Object $gameService | Where-Object { $_.Names -ccontains "/$Name" }
        if ($container.ImageID -ceq $ImageId) {
            if ($container.State -eq 'running' -and $container.Status -match '\(healthy\)') {
                if (-not ($container.Mounts | Where-Object { $_.Destination -ceq '/data' -and $_.Name -ceq $dataVolume })) {
                    throw "新容器的 /data 卷与更新前不一致 $dataVolume"
                }
                return $container
            }
            # 极空间重建后可能只创建容器，需要单独启动项目。
            if (-not $startRequested -and $container.State -in 'created', 'exited') {
                try {
                    Invoke-Zspace docker compose start $projectId --yes 2>$null | Out-Null
                    $startRequested = $true
                    Write-Host "==> 已提交极空间项目启动 $projectId"
                } catch {
                    $startError = $_.Exception.Message
                }
            }
        }
        Start-Sleep -Seconds 3
    } while ([DateTime]::UtcNow -lt $deadline)
    throw "容器未通过健康检查 $($container.Status) $startError"
}

$lock = [Threading.Mutex]::new($false, 'Local\JiangguanDeploy')
$locked = $false
try {
    try { $locked = $lock.WaitOne(0) } catch [Threading.AbandonedMutexException] { $locked = $true }
    if (-not $locked) { throw '另一个江关对弈部署正在运行' }
    if (-not (Test-Path -LiteralPath $nasCompose -PathType Leaf)) {
        throw "找不到极空间挂载盘上的项目配置 $nasCompose"
    }

    $project = Get-NasDocker projects | Where-Object id -CEQ $projectId
    if (-not $project.pathValid -or $project.filePath -cne "$nasHostDir/$composeRelativePath") {
        throw "极空间项目 $projectId 的配置路径与挂载目录不对应"
    }
    $archiveDirs = @($nasDocker)
    if (Test-Path -LiteralPath $dist -PathType Container) { $archiveDirs += $dist }
    $archive = Get-ChildItem -LiteralPath $archiveDirs -Filter 'jiangguan-v*.tar' -File |
        Where-Object Name -Match '^jiangguan-v\d+\.\d+\.tar$' |
        Sort-Object @{ Expression = { [version]($_.BaseName -replace '^jiangguan-v', '') }; Descending = $true },
                    @{ Expression = { $_.DirectoryName -ieq $dist }; Descending = $true } |
        Select-Object -First 1
    if (-not $archive) { throw 'dist 和极空间挂载目录中都没有江关对弈镜像包' }

    $manifestJson = & $windowsTar -xOf $archive.FullName manifest.json
    if ($LASTEXITCODE -ne 0) { throw "无法读取镜像包清单 $($archive.FullName)" }
    $manifest = ConvertFrom-Json -InputObject ($manifestJson -join "`n")
    $entry = @($manifest)[0]
    $containerName = $archive.BaseName
    $image = $containerName -replace '^jiangguan-', 'jiangguan:'
    if (@($manifest).Count -ne 1 -or @($entry.RepoTags).Count -ne 1 -or @($entry.RepoTags)[0] -cne $image -or
        $entry.Config -cnotmatch '^([0-9a-f]{64})\.json$') {
        throw "镜像包清单与文件名不匹配 $($archive.Name)"
    }
    $imageId = "sha256:$($Matches[1])"
    $nasArchive = Join-Path $nasDocker $archive.Name
    $hostArchive = "$nasHostDir/$($archive.Name)"

    $originalCompose = [IO.File]::ReadAllText($nasCompose)
    # 仅编辑 jiangguan 服务的配置块，保留其他服务和现有部署参数。
    $serviceConfig = [regex]::Match($originalCompose, '(?m)^(?<indent> +)jiangguan:[ \t]*(?:#[^\r\n]*)?\r?\n(?:^\k<indent> [^\r\n]*(?:\r?\n|\z)|^[ \t]*(?:#[^\r\n]*)?\r?\n)*')
    $imageLine = [regex]::new('(?m)^(?<indent> +)(?<key>image:[ \t]*)(?<quote>["'']?)(?<image>jiangguan(?:-duel)?:[A-Za-z0-9_.-]+)\k<quote>(?=[ \t]*(?:#[^\r\n]*)?\r?$)')
    $composeImages = $imageLine.Matches($serviceConfig.Value)
    if ($composeImages.Count -ne 1) { throw '找不到唯一的 jiangguan 服务镜像配置' }
    $previousImage = $composeImages[0].Groups['image'].Value
    $propertyIndent = [regex]::Escape($composeImages[0].Groups['indent'].Value)
    $nameLine = [regex]::new('(?m)^(?<prefix>' + $propertyIndent + 'container_name:[ \t]*)(?<name>[^#\r\n]*?)(?=[ \t]*(?:#[^\r\n]*)?\r?$)')
    $nameMatches = $nameLine.Matches($serviceConfig.Value)
    if ($nameMatches.Count -gt 1) { throw 'jiangguan 服务的 container_name 重复' }

    $imageReplacement = '${indent}${key}${quote}' + $image + '${quote}'
    $previousContainerName = "$projectId-jiangguan-1"
    if ($nameMatches.Count -eq 0) {
        $lineBreak = if ($serviceConfig.Value.Contains("`r`n")) { "`r`n" } else { "`n" }
        $imageReplacement = '${indent}container_name: ' + $containerName + $lineBreak + $imageReplacement
        $newService = $imageLine.Replace($serviceConfig.Value, $imageReplacement)
    } else {
        $previousContainerName = $nameMatches[0].Groups['name'].Value.Trim().Trim('"').Trim("'")
        $newService = $imageLine.Replace($serviceConfig.Value, $imageReplacement)
        $newService = $nameLine.Replace($newService, ('${prefix}' + $containerName))
    }
    $newCompose = $originalCompose.Substring(0, $serviceConfig.Index) + $newService +
        $originalCompose.Substring($serviceConfig.Index + $serviceConfig.Length)

    $containers = @(Get-NasDocker ps)
    $projectContainers = @($containers | Where-Object $gameService)
    if ($containers | Where-Object { $_.Names -ccontains "/$containerName" -and $_.Id -notin $projectContainers.Id }) {
        throw "容器名称 $containerName 已被其他项目使用"
    }
    $current = $projectContainers | Where-Object { $_.Names -ccontains "/$previousContainerName" } | Select-Object -First 1
    if (-not $current) { $current = $projectContainers | Select-Object -First 1 }
    if ($current -and -not ($current.Mounts | Where-Object { $_.Destination -ceq '/data' -and $_.Name -ceq $dataVolume })) {
        throw "当前容器的 /data 卷与 Compose 项目 $projectId 不匹配"
    }

    Write-Host "==> 确认挂载盘上的镜像包 $nasArchive"
    $fromDist = $archive.DirectoryName -ieq $dist
    if ($fromDist) {
        $localHash = (Get-FileHash -LiteralPath $archive.FullName -Algorithm SHA256).Hash
        if (-not (Test-Path -LiteralPath $nasArchive -PathType Leaf)) {
            $upload = "$nasArchive.uploading"
            Copy-Item -LiteralPath $archive.FullName -Destination $upload -Force
            if ((Get-FileHash -LiteralPath $upload -Algorithm SHA256).Hash -cne $localHash) {
                throw "挂载盘副本校验失败 $upload"
            }
            Move-Item -LiteralPath $upload -Destination $nasArchive
        }
        if ((Get-FileHash -LiteralPath $nasArchive -Algorithm SHA256).Hash -cne $localHash) {
            throw "挂载盘上已有内容不同的同名镜像包 $nasArchive"
        }
    }

    $imagesOnNas = @(Get-NasDocker images)
    $imageOnNas = $imagesOnNas | Where-Object { $_.RepoTags -ccontains $image }
    if ($imageOnNas -and $imageOnNas.Id -cne $imageId) { throw "极空间上已有内容不同的同名镜像 $image" }
    if ($fromDist -or -not $imageOnNas) {
        $deadline = [DateTime]::UtcNow.AddSeconds(60)
        do {
            try { $remoteFile = Invoke-Zspace info "$nasFileDir/$($archive.Name)" 2>$null } catch { $remoteFile = $null }
            if ($remoteFile.size -eq $archive.Length) { break }
            Start-Sleep -Seconds 2
        } while ([DateTime]::UtcNow -lt $deadline)
        if ($remoteFile.size -ne $archive.Length) { throw "极空间未收到完整镜像包 $nasArchive" }
    }
    if (-not $imageOnNas) {
        Write-Host "==> 导入极空间镜像 $image"
        Invoke-Zspace docker load $hostArchive --yes | Out-Null
        $imageOnNas = Get-NasDocker images | Where-Object { $_.RepoTags -ccontains $image }
        if ($imageOnNas.Id -cne $imageId) { throw "镜像导入后校验失败 $image" }
    }

    $composeChanged = $newCompose -cne $originalCompose
    try {
        if ($composeChanged) { Set-NasCompose $newCompose }
        if ($composeChanged -or $current.ImageID -cne $imageId -or $current.Names -cnotcontains "/$containerName") {
            Write-Host "==> 重建极空间项目 $projectId"
            Invoke-Zspace docker compose rebuild $projectId --yes | Out-Null
        }
        $running = Wait-NasContainer $imageId $containerName
    } catch {
        $deploymentError = $_
        if ($composeChanged) {
            try {
                Set-NasCompose $originalCompose
                $rollbackImage = $imagesOnNas | Where-Object { $_.RepoTags -ccontains $previousImage }
                if (-not $rollbackImage) { throw "找不到原镜像 $previousImage" }
                $rollbackContainer = Get-NasDocker ps | Where-Object $gameService | Where-Object { $_.Names -ccontains "/$previousContainerName" }
                if ($rollbackContainer.ImageID -cne $rollbackImage.Id) {
                    Invoke-Zspace docker compose rebuild $projectId --yes | Out-Null
                }
                Wait-NasContainer $rollbackImage.Id $previousContainerName | Out-Null
                Write-Warning "已恢复 $previousImage，原服务通过健康检查"
            } catch {
                Write-Warning "恢复原服务失败 $($_.Exception.Message)"
            }
        }
        throw $deploymentError
    }

    Write-Host '==> 清理旧容器和未被使用的江关对弈镜像'
    $oldContainers = Get-NasDocker ps | Where-Object $gameService | Where-Object {
        $_.Id -ne $running.Id -and $_.State -in 'exited', 'created', 'dead'
    }
    foreach ($old in $oldContainers) { Invoke-Zspace docker op remove $old.Id --yes | Out-Null }
    $inUse = @(Get-NasDocker ps | ForEach-Object ImageID)
    $version = [version]($image -replace '^jiangguan:v', '')
    $oldImages = Get-NasDocker images | Where-Object {
        $tags = @($_.RepoTags)
        $olderTags = @($tags | Where-Object {
            $_ -cmatch '^jiangguan(?:-duel)?:v?(\d+\.\d+(?:\.\d+)?)$' -and [version]$Matches[1] -lt $version
        })
        $_.Id -cne $imageId -and $_.Id -notin $inUse -and $olderTags.Count -gt 0 -and $olderTags.Count -eq $tags.Count
    }
    foreach ($old in $oldImages) { Invoke-Zspace docker rmi $old.Id --yes | Out-Null }

    if ($fromDist) { Remove-Item -LiteralPath $archive.FullName }
    Write-Host "==> 容器 $containerName 已使用 $image，状态 $($running.Status)"
} finally {
    if ($locked) { $lock.ReleaseMutex() }
    $lock.Dispose()
}
