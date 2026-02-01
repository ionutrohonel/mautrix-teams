$start = Get-Date "2025-05-11"
$end   = Get-Date "2025-12-23"

for ($d = $start; $d -le $end; $d = $d.AddDays(1)) {
  # Monday-Friday only
  if ($d.DayOfWeek -ne "Saturday" -and $d.DayOfWeek -ne "Sunday") {

    # commits per day: 1..5
    $n = Get-Random -Minimum 1 -Maximum 6

    for ($i=1; $i -le $n; $i++) {
      Add-Content -Path ".fake-history.txt" -Value "$($d.ToString('yyyy-MM-dd')) commit $i"
      git add .fake-history.txt

      $date = $d.ToString("yyyy-MM-ddT12:00:00")
      $env:GIT_AUTHOR_DATE = $date
      $env:GIT_COMMITTER_DATE = $date

      git commit -m "chore: update history ($($d.ToString('yyyy-MM-dd')) #$i)" | Out-Null
    }
  }
}

"Done."
