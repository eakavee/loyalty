# Copy all .env.example files to .env files
for file in $(find . -name '.env.example');
do
  destfile=$(echo $file | sed "s/.\{8\}$//")
  cp $file $destfile
done
