$ErrorActionPreference = "Stop"
$base = if ($env:BASE) { $env:BASE } else { "http://localhost:8080" }

function Post($path, $hash) {
    Invoke-RestMethod -Method Post "$base$path" -ContentType "application/json" -Body ($hash | ConvertTo-Json -Compress)
}
function Get-Json($path) {
    Invoke-RestMethod "$base$path"
}
function Status($method, $path, $hash) {
    $body = if ($hash) { $hash | ConvertTo-Json -Compress } else { $null }
    try {
        $resp = Invoke-WebRequest -Method $method "$base$path" -ContentType "application/json" -Body $body -UseBasicParsing
        return [int]$resp.StatusCode
    } catch {
        $r = $_.Exception.Response
        if ($r) { return [int]$r.StatusCode }
        return -1
    }
}

Write-Host "== health =="
Get-Json "/healthz" | ConvertTo-Json -Compress

Write-Host "`n== системный счёт-эмитент USD =="
$sys = Post "/accounts/system" @{ currency = "USD" }
Write-Host "system id = $($sys.id)"

Write-Host "`n== два пользовательских счёта =="
$u1 = Post "/accounts/user" @{ user_id = "alice"; currency = "USD" }
$u2 = Post "/accounts/user" @{ user_id = "bob";   currency = "USD" }
Write-Host "alice = $($u1.id)"
Write-Host "bob   = $($u2.id)"

Write-Host "`n== пополнение alice на `$50.00 (5000) =="
Post "/deposit" @{ to = $u1.id; amount = 5000; key = "dep-1" } | ConvertTo-Json -Compress

Write-Host "`n== перевод `$20.00 alice -> bob =="
$tx = Post "/transfer" @{ from = $u1.id; to = $u2.id; amount = 2000; key = "tr-1" }
$tx | ConvertTo-Json -Compress

Write-Host "`n== снятие `$10.00 у bob =="
Post "/withdraw" @{ from = $u2.id; amount = 1000; key = "wd-1" } | ConvertTo-Json -Compress

Write-Host "`n== балансы (ожидаем alice=3000, bob=1000, system=-4000) =="
Write-Host "alice  : $((Get-Json "/accounts/$($u1.id)").balance)"
Write-Host "bob    : $((Get-Json "/accounts/$($u2.id)").balance)"
Write-Host "system : $((Get-Json "/accounts/$($sys.id)").balance)"

Write-Host "`n== транзакция перевода по id =="
Get-Json "/transactions/$($tx.id)" | ConvertTo-Json -Depth 5

Write-Host "`n== идемпотентность: повтор dep-1 с другой суммой -> баланс НЕ меняется =="
Post "/deposit" @{ to = $u1.id; amount = 9999; key = "dep-1" } | Out-Null
Write-Host "alice всё ещё 3000: $((Get-Json "/accounts/$($u1.id)").balance)"

Write-Host "`n== ошибки-инварианты (код ответа) =="
Write-Host "freeze alice:             $(Status Post "/accounts/$($u1.id)/freeze" $null)"
Write-Host "пополнение frozen (422):  $(Status Post "/deposit" @{ to = $u1.id; amount = 100; key = "dep-x" })"
Write-Host "овердрафт (422):          $(Status Post "/withdraw" @{ from = $u2.id; amount = 999999; key = "wd-x" })"
Write-Host "неизвестная валюта (422): $(Status Post "/accounts/user" @{ user_id = "x"; currency = "XYZ" })"
Write-Host "дубль системного (409):   $(Status Post "/accounts/system" @{ currency = "USD" })"
Write-Host "счёт не найден (404):      $(Status Get "/accounts/nope" $null)"
