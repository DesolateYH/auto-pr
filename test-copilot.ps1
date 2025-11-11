# Test script for Copilot API integration
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Testing Copilot API Integration" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Check if Copilot API is running
Write-Host "1. Checking Copilot API availability..." -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "http://localhost:4141/v1/models" -Method GET -TimeoutSec 5 -ErrorAction Stop
    Write-Host "✅ Copilot API is running!" -ForegroundColor Green
    Write-Host "   Status: $($response.StatusCode)" -ForegroundColor Gray
} catch {
    Write-Host "❌ Copilot API is not accessible at http://localhost:4141" -ForegroundColor Red
    Write-Host "   Error: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host ""
    Write-Host "Please make sure Copilot API is running with:" -ForegroundColor Yellow
    Write-Host "   npx copilot-api@latest start" -ForegroundColor Cyan
    exit 1
}

Write-Host ""
Write-Host "2. Checking config.json settings..." -ForegroundColor Yellow
$config = Get-Content "config.json" | ConvertFrom-Json
if ($config.claude.copilot_api.enabled) {
    Write-Host "✅ Copilot API is enabled in config" -ForegroundColor Green
    Write-Host "   Base URL: $($config.claude.copilot_api.base_url)" -ForegroundColor Gray
} else {
    Write-Host "❌ Copilot API is disabled in config" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "3. Testing simple API call..." -ForegroundColor Yellow
$testRequest = @{
    model = "gpt-4.1"
    messages = @(
        @{
            role = "user"
            content = "Please respond with a simple JSON object: {`"test`": `"success`"}"
        }
    )
    stream = $false
} | ConvertTo-Json -Depth 10

try {
    $response = Invoke-WebRequest -Uri "http://localhost:4141/v1/chat/completions" `
        -Method POST `
        -ContentType "application/json" `
        -Body $testRequest `
        -TimeoutSec 30 `
        -ErrorAction Stop

    Write-Host "✅ API call successful!" -ForegroundColor Green
    Write-Host "   Status: $($response.StatusCode)" -ForegroundColor Gray
    $result = $response.Content | ConvertFrom-Json
    if ($result.choices.Count -gt 0) {
        Write-Host "   Response: $($result.choices[0].message.content.Substring(0, [Math]::Min(100, $result.choices[0].message.content.Length)))..." -ForegroundColor Gray
    }
} catch {
    Write-Host "❌ API call failed" -ForegroundColor Red
    Write-Host "   Error: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "✅ All tests passed!" -ForegroundColor Green
Write-Host "Copilot API is ready to use with auto-pr" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "You can now run auto-pr with:" -ForegroundColor Yellow
Write-Host "   .\auto-pr-copilot.exe -repo <repo-url> -config config.json" -ForegroundColor Cyan

