import os
import sys
from ollama import Client
from resumate.cli.args.parser import parse

def main():
    api_key = os.environ.get('OLLAMA_API_KEY')

    if not api_key:
        raise RuntimeError('An Ollama API key is required')

    args = parse()

    url = 'https://ollama.com'
    headers = {'Authorization': 'Bearer ' + api_key}
    client = Client(host=url, headers=headers)
    model = args.model
    messages = [
      {'role': 'user', 'content': 'Why is the sky blue?'},
    ]

    print("Looking for model:", model)
#     response = client.chat(
#         model=model,
#         messages=messages,
#         stream=False
#     )
#
#     print(response.message.content, end='', flush=True)
#
if __name__ == "__main__":
    main()
