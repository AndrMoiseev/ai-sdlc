from .orders.wiring import build_total


def main():
    total = build_total()
    print(total("tea", 2))
