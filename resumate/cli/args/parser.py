import argparse

def parse():
    parser = argparse.ArgumentParser(
        prog="Resumate CLI",
        description="Tailors your resume to an specified Job Description",
        usage='%(prog)s [options]',
        add_help=True,
    )

    parser.add_argument("-r", "--resume", type=str, default="", help="Your resume in PDF/Docx", required=True)
    parser.add_argument("-j", "--job", type=str, default="", help="Job description to tailor your resume to", required=True)
    parser.add_argument("-m", "--model", type=str, default="gpt-oss:20b", help="See https://docs.ollama.com/api/tags")
    parser.add_argument("-mm", "--model-mode", type=str, default="cloud", help="Where to look the model from cloud or local")

    return parser.parse_args()
