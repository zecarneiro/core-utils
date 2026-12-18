
function Get-WifiInfo {

    $output = netsh wlan show interfaces 2>$null

    if (-not $output) {
        return $null
    }

    $ssid = $output |
        Select-String '^\s*SSID\s*:\s*(.+)$' |
        Select-Object -First 1

    $signal = $output |
        Select-String '^\s*(?:Signal|Sinal)\s*:\s*(\d+)%' |
        Select-Object -First 1

    if (-not $ssid -or -not $signal) {
        return $null
    }

    return @{
        Name   = $ssid.Matches[0].Groups[1].Value.Trim()
        Signal = [int]$signal.Matches[0].Groups[1].Value
    }
}

function Get-SignalClassification {
    param([int]$Signal)

    if ($Signal -ge 90) {
        return "Excellent"
    }
    elseif ($Signal -ge 70) {
        return "Good"
    }
    elseif ($Signal -ge 40) {
        return "Weak"
    }
    else {
        return "Poor"
    }
}

function Main {

    $wifi = Get-WifiInfo

    if ($null -eq $wifi) {
        Write-Host "Error: Unable to retrieve Wi-Fi information."
        Write-Host "Please check your Wi-Fi connection."
        return
    }

    Write-Host "------------------------------"
    Write-Host "       Wi-Fi Monitor"
    Write-Host "------------------------------"
    Write-Host "Network:       $($wifi.Name)"
    Write-Host "Signal:        $($wifi.Signal)%"
    Write-Host "Quality:       $(Get-SignalClassification $wifi.Signal)"
    Write-Host "------------------------------"
}

Main
