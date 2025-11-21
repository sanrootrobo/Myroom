#!/bin/bash

# Path to your JSON file
JSON_FILE="items.json"

# Check if jq is installed
if ! command -v jq &> /dev/null
then
    echo "❌ jq is required but not installed. Install it first."
    exit 1
fi

# Loop over each item in JSON array
jq -c '.[]' "$JSON_FILE" | while read -r item; do
  response=$(curl -s -o /dev/null -w "%{http_code}" -X POST http://localhost:8080/add \
    -H "Content-Type: application/json" \
    -d "$item")
  
  if [ "$response" -eq 201 ]; then
    echo "✅ Added: $item"
  else
    echo "❌ Failed to add: $item (HTTP $response)"
  fi
done

