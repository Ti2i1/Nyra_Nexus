"""The inventory record and the common field rules."""

from dataclasses import dataclass


class CatalogError(ValueError):
    """An input or business-rule error suitable for display."""


@dataclass(frozen=True)
class Asset:
    key: str
    label: str
    site: str
    quantity: int

    def __post_init__(self):
        if not isinstance(self.key, str) or not 1 <= len(self.key) <= 24:
            raise CatalogError("invalid key")
        if not all(char in "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_" for char in self.key):
            raise CatalogError("invalid key")
        for value in (self.label, self.site):
            if (not isinstance(value, str) or not value.strip() or value != value.strip()
                    or len(value) > 80 or any(ord(char) < 32 for char in value)):
                raise CatalogError("invalid label or site")
        if type(self.quantity) is not int or not 0 <= self.quantity <= 1_000_000:
            raise CatalogError("invalid quantity")

    def as_dict(self):
        return {"key": self.key, "label": self.label, "site": self.site, "quantity": self.quantity}
