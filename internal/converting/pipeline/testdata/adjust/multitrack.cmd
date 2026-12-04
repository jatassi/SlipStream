# multitrack: made with ffmpeg 6.1.1 (Ubuntu); the fields ParseProbe reads match the bundled 8.1.3's.
printf '1\n00:00:00,000 --> 00:00:01,000\nHi\n' > en.srt
printf ';FFMETADATA1\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=0\nEND=1000\ntitle=One\n[CHAPTER]\nTIMEBASE=1/1000\nSTART=1000\nEND=2000\ntitle=Two\n' > ch.txt
head -c 2048 /dev/zero > font.ttf
ffmpeg -v error -y -f lavfi -i testsrc2=size=320x180:rate=24000/1001:duration=2 -f lavfi -i "sine=f=440:d=2,aformat=channel_layouts=5.1" -f lavfi -i sine=f=330:d=2 -f lavfi -i sine=f=220:d=2 -i en.srt -i ch.txt \
 -map 0:v -map 1:a -map 2:a -map 3:a -map 4:s -map_chapters 5 -attach font.ttf -metadata:s:t mimetype=application/x-truetype-font \
 -c:v libx264 -preset ultrafast -c:a:0 ac3 -c:a:1 aac -c:a:2 aac -c:s srt \
 -metadata:s:a:0 language=eng -disposition:a:0 default -metadata:s:a:1 language=fre -metadata:s:a:1 "title=Commentaire du réalisateur" -disposition:a:1 comment \
 -metadata:s:a:2 language=eng -metadata:s:a:2 "title=Stereo, added by SlipStream" -metadata:s:a:2 SLIPSTREAM_ADDED=1 -disposition:a:2 0 \
 -metadata:s:s:0 language=eng -fflags +bitexact -flags:v +bitexact -flags:a +bitexact multitrack.mkv
ffprobe -v error -print_format json -show_format -show_streams -show_chapters multitrack.mkv > multitrack.probe.json
