"""create part table

Revision ID: 7dddb772142a
Revises: f6edde33c28b
Create Date: 2025-09-25 15:11:57.573146

"""

from typing import Sequence, Union

from alembic import op
from sqlalchemy import BigInteger, Column, ForeignKey, Integer, String


# revision identifiers, used by Alembic.
revision: str = "7dddb772142a"
down_revision: Union[str, Sequence[str], None] = "f6edde33c28b"
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
    op.create_table(
        "part",
        Column("brand_id", BigInteger, ForeignKey("brand.id")),
        Column("shop_id", BigInteger, ForeignKey("shop.id")),
        Column("name", String),
        Column("url", String),
        Column("price", Integer),
    )


def downgrade() -> None:
    op.drop_table("part")
