curl --silent --show-error \
    http://127.0.0.1:11434/v1/chat/completions \
    -H 'Content-Type: application/json' \
    -d '{
      "model": "qwen3-vl:4b-instruct",
      "messages": [
        {
          "role": "system",
          "content": "Extract marketplace listing fields. Return valid JSON only, with this shape: {\"patches\":[{\"field\":\"string\",\"value\":\"string or integer\",\"evidence_kind\":\"explicit_text\",
          \"evidence_source_id\":\"UUID\",\"evidence_excerpt\":\"string\",\"confidence\":\"high\"}]}. Do not invent unsupported values."
        },
        {
          "role": "user",
          "content": "Seller message ID: 52a13fbf-ff43-408a-ad50-224c25523143\nAllowed fields: color, condition, price\nSeller text: This red suit is brand new and costs 12,500 rupees"
        }
      ],
      "response_format": {
        "type": "json_object"
      },
      "enable_thinking": false,
      "temperature": 0,
      "max_tokens": 512
    }'
