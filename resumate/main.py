import os
import sys
from ollama import Client

def main():
    api_key = os.environ.get('OLLAMA_API_KEY')

    if not api_key:
        raise RuntimeError('An Ollama API key is required')

    url = 'https://ollama.com'
    headers = {'Authorization': 'Bearer ' + api_key}

    client = Client(host=url, headers=headers)

    messages = [
      {'role': 'user', 'content': 'Why is the sky blue?'},
    ]

    model = 'gpt-oss:20b'

    has_valid_args = len(sys.argv) == 3
    if has_valid_args:
        first_arg = sys.argv[1]
        second_arg = sys.argv[2]

        if first_arg == '--model' or first_arg == '-m':
            model = second_arg

    print("Looking for model:", model)
    response = client.chat(
        model=model,
        messages=messages,
        stream=False
    )

    print(response.message.content, end='', flush=True)

if __name__ == "__main__":
    main()
