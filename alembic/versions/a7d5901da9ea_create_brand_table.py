"""create brand table

Revision ID: a7d5901da9ea
Revises:
Create Date: 2025-09-25 14:10:50.541314

"""

from typing import Sequence, Union

from alembic import op
from sqlalchemy import BigInteger, Column, Identity, Integer, String


# revision identifiers, used by Alembic.
revision: str = "a7d5901da9ea"
down_revision: Union[str, Sequence[str], None] = None
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
    brand_table = op.create_table(
        "brand",
        Column(
            "id",
            BigInteger().with_variant(Integer, "sqlite"),
            Identity(),
            primary_key=True,
        ),
        Column("name", String(), nullable=False),
    )
    op.bulk_insert(
        brand_table, [{"name": "AMD"}, {"name": "Intel"}, {"name": "NVidia"}]
    )


def downgrade() -> None:
    op.drop_table("brand")
