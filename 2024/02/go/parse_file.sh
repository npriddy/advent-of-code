
#!/bin/bash

input_file="$1"

if [[ ! -f "$input_file" ]]; then
    echo "Input file not found!"
    exit 1
fi

awk '
{
    gsub(/[[:space:]]+/, "", $1)
    gsub(/[[:space:]]+/, "", $2)
    print $1 >> "col0.txt"
    print $2 >> "col1.txt"
}
' "$input_file"

echo "Done: whitespace removed, columns split to col0.txt and col1.txt."
