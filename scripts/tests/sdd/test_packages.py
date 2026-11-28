"""Repository pytest entry point for the same per-skill structural checks."""
import pytest

from check_packages import PACKAGES, check_resources


@pytest.mark.parametrize("name", PACKAGES)
def test_resources(name):
    check_resources(name)
