# loudnorm: a measure's error output, ffmpeg 6.1.1 (Ubuntu).
ffmpeg -hide_banner -nostats -y -f lavfi -i "sine=f=440:d=5,volume=0.3" -map 0:a:0 -af aformat=channel_layouts=stereo,loudnorm=I=-24:TP=-2:LRA=7:print_format=json -f null - 2> loudnorm.txt
