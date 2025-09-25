"""create shop table

Revision ID: f6edde33c28b
Revises: a7d5901da9ea
Create Date: 2025-09-25 14:43:29.968086

"""

from typing import Sequence, Union

from alembic import op
from sqlalchemy import BigInteger, Column, Identity, Integer, String


# revision identifiers, used by Alembic.
revision: str = "f6edde33c28b"
down_revision: Union[str, Sequence[str], None] = "a7d5901da9ea"
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
    shop_table = op.create_table(
        "shop",
        Column(
            "id",
            BigInteger().with_variant(Integer, "sqlite"),
            Identity(),
            primary_key=True,
            autoincrement=True,
        ),
        Column("name", String(), nullable=False),
    )
    op.bulk_insert(
        shop_table, [{"name": "DNS"}, {"name": "WB"}, {"name": "OZON"}]
    )


def downgrade() -> None:
    op.drop_table("shop")
