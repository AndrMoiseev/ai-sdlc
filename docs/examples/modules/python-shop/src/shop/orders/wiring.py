from functools import partial

from ..catalog import unit_price
from .service import order_total


def build_total():
    return partial(order_total, unit_price)
