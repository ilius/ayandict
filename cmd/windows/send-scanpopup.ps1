function Send-AyanDictScanPopup {
    param(
        [Parameter(Mandatory = $true)]
        [AllowEmptyString()]
        [string]$Query,
        [switch]$ShowErrors
    )

    $sid = [System.Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    $pipeName = "ayandict-$sid"
    $client = [System.IO.Pipes.NamedPipeClientStream]::new(
        ".",
        $pipeName,
        [System.IO.Pipes.PipeDirection]::Out
    )

    $errorMessage = $null
    try {
        $client.Connect(1000)
        $bytes = [System.Text.Encoding]::UTF8.GetBytes("scanpopup:$Query`n")
        $client.Write($bytes, 0, $bytes.Length)
        $client.Flush()
    } catch {
        $errorMessage = $_.Exception.Message
    } finally {
        $client.Dispose()
    }

    if ($null -ne $errorMessage) {
        $message = "Failed to send scan popup to AyanDict (pipe \\.\pipe\$pipeName): $errorMessage"
        if ($ShowErrors) {
            try {
                Add-Type -AssemblyName System.Windows.Forms
                [void][System.Windows.Forms.MessageBox]::Show(
                    $message,
                    "AyanDict Scan Selection",
                    [System.Windows.Forms.MessageBoxButtons]::OK,
                    [System.Windows.Forms.MessageBoxIcon]::Error
                )
            } catch {
                [Console]::Error.WriteLine($message)
            }
        } else {
            [Console]::Error.WriteLine($message)
        }
        exit 1
    }
}
