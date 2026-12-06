$ErrorActionPreference = 'Stop'
$projectDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Push-Location $projectDir
$secureToken = Read-Host 'Telegram bot token (hidden)' -AsSecureString
$ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secureToken)
try {
  $env:NEXUS_TELEGRAM_BOT_TOKEN = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr)
  $ids = Read-Host 'Allowed private chat ID(s), blank = discover'
  if ([string]::IsNullOrWhiteSpace($ids)) { go run . discover; exit $LASTEXITCODE }
  $env:NEXUS_TELEGRAM_ALLOWED_CHAT_IDS = $ids
  $env:NEXUS_TELEGRAM_DEFAULT_MODEL = Read-Host 'Default local model (blank = first installed)'
  $env:NEXUS_OLLAMA_URL = 'http://127.0.0.1:11434'
  go run .
  exit $LASTEXITCODE
}
finally {
  if ($ptr -ne [IntPtr]::Zero) { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr) }
  Remove-Item Env:NEXUS_TELEGRAM_BOT_TOKEN,Env:NEXUS_TELEGRAM_ALLOWED_CHAT_IDS,Env:NEXUS_TELEGRAM_DEFAULT_MODEL,Env:NEXUS_OLLAMA_URL -ErrorAction SilentlyContinue
  Pop-Location
}
