# Install the imgplug CLI on Windows from GitHub Releases.
#
#   irm https://vt-cli.lutaonan.com/install.ps1 | iex
#
# Environment:
#   IMGPLUG_VERSION      release tag to install, such as v0.1.0 (default: latest)
#   IMGPLUG_INSTALL_DIR  where to put imgplug.exe
#                          (default: %LOCALAPPDATA%\Programs\imgplug)
#   IMGPLUG_DOWNLOAD_URL base URL holding the release files, for a mirror
#                          (default: the GitHub release for IMGPLUG_VERSION)
#
# The archive's SHA-256 is checked against the release's checksums.txt, and
# the install directory is added to the user's PATH once.

# A script block, not a script: `iex` runs this in the caller's session, so
# `exit` would close their window and variables would leak into it.
& {
	$ErrorActionPreference = 'Stop'
	# Invoke-WebRequest draws a progress bar per chunk on Windows PowerShell,
	# which slows downloads many times over.
	$ProgressPreference = 'SilentlyContinue'
	# Windows PowerShell 5.1 may default to TLS 1.0, which GitHub refuses.
	[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

	$repo = 'djyde/vibetoken-cli'
	$version = if ($env:IMGPLUG_VERSION) { $env:IMGPLUG_VERSION } else { 'latest' }
	$dir = if ($env:IMGPLUG_INSTALL_DIR) { $env:IMGPLUG_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\imgplug' }

	# The OS architecture, not the process's: x64 PowerShell on an ARM PC
	# runs emulated and reports AMD64 in PROCESSOR_ARCHITECTURE.
	$osArch = try { [string][Runtime.InteropServices.RuntimeInformation]::OSArchitecture } catch { $env:PROCESSOR_ARCHITECTURE }
	$arch = switch ($osArch) {
		{ $_ -in 'X64', 'AMD64' } { 'amd64'; break }
		'Arm64' { 'arm64'; break }
		default { throw "unsupported CPU architecture: $osArch" }
	}

	$base = if ($env:IMGPLUG_DOWNLOAD_URL) { $env:IMGPLUG_DOWNLOAD_URL.TrimEnd('/') }
	elseif ($version -eq 'latest') { "https://github.com/$repo/releases/latest/download" }
	else { "https://github.com/$repo/releases/download/$version" }
	$archive = "imgplug_windows_$arch.zip"

	$tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
	New-Item -ItemType Directory $tmp | Out-Null
	try {
		Write-Host "Downloading $archive ($version)..."
		Invoke-WebRequest -UseBasicParsing "$base/$archive" -OutFile (Join-Path $tmp $archive)
		Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt')

		$expected = foreach ($line in Get-Content (Join-Path $tmp 'checksums.txt')) {
			$hash, $name = $line -split '\s+', 2
			if ($name -and $name.TrimStart('*') -eq $archive) { $hash }
		}
		if (-not $expected) { throw "$archive is not listed in checksums.txt" }
		$actual = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $archive)).Hash
		if ($actual -ne $expected) { throw "checksum mismatch for $archive (expected $expected, got $actual)" }

		Expand-Archive (Join-Path $tmp $archive) (Join-Path $tmp 'x') -Force
		New-Item -ItemType Directory -Force $dir | Out-Null
		Copy-Item (Join-Path $tmp 'x\imgplug.exe') (Join-Path $dir 'imgplug.exe') -Force
	} finally {
		Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
	}
	$exe = Join-Path $dir 'imgplug.exe'
	Write-Host "Installed $(& $exe version)"

	# Read and write the user PATH in the registry as stored: through
	# [Environment] it comes back with %VARS% expanded and would be saved
	# that way, breaking entries such as %USERPROFILE%\bin.
	$key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
	$userPath = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
	$norm = { param($p) [Environment]::ExpandEnvironmentVariables($p).TrimEnd('\') }
	$entries = $userPath -split ';' | Where-Object { $_ }
	if (-not ($entries | Where-Object { (& $norm $_) -ieq (& $norm $dir) })) {
		$key.SetValue('Path', (@($entries) + $dir) -join ';', 'ExpandString')
		# Setting a variable through [Environment] tells running programs,
		# such as Explorer, that the environment changed; this one is removed
		# right away.
		[Environment]::SetEnvironmentVariable('IMGPLUG_INSTALLER', '1', 'User')
		[Environment]::SetEnvironmentVariable('IMGPLUG_INSTALLER', $null, 'User')
		Write-Host "Added $dir to your PATH. Terminals that were already open need a restart."
	}
	$key.Close()
	# This window can use it right away.
	if (-not (($env:Path -split ';') | Where-Object { $_.TrimEnd('\') -ieq $dir.TrimEnd('\') })) {
		$env:Path = "$env:Path;$dir"
	}
	Write-Host 'Next: imgplug provider add vibetoken'
}
