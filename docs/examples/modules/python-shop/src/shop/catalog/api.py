from decimal import Decimal


def unit_price(product):
    return {"tea": Decimal("3.50"), "coffee": Decimal("5.00")}[product]
