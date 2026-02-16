import os
import argparse

def _file_path_with_ext(*extensions):
    def validator(path):
        if not os.path.isfile(path):
            raise argparse.ArgumentTypeError(f"File not found: {path}")

        ext = os.path.splitext(path)[1].lower()
        if ext not in extensions:
            raise argparse.ArgumentTypeError(
                f"Invalid file type: {ext}. Allowed: {', '.join(extensions)}"
            )

        return path
    return validator

def parse():
    parser = argparse.ArgumentParser(
        prog="Resumate CLI",
        description="Tailors your resume to an specified Job Description",
        usage='%(prog)s [options]',
        add_help=True,
    )

    parser.add_argument("-r", "--resume", type=_file_path_with_ext(".pdf", ".docx"), default="", help="path to your resume in pdf/docx", required=True)
    parser.add_argument("-j", "--job", type=str, default="", help="job description to tailor your resume to", required=True)
    parser.add_argument("-m", "--model", type=str, default="gpt-oss:20b", help="see https://docs.ollama.com/api/tags")
    parser.add_argument("-mm", "--model-mode", type=str, default="cloud", help="where to look the model from cloud or local")

    return parser.parse_args()
