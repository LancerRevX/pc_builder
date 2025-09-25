from argparse import ArgumentParser
import sys

from console import brands

parser = ArgumentParser("pcbuilder", "usage", "desc", "epilog")
parser.add_argument("command")
args = parser.parse_args()

match args.command:
    case 'brands':
        brands.list_brands()
    case _:
        print("Unknown command:", args.command)
        parser.print_help()
        sys.exit(1)