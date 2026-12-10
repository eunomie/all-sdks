from __future__ import annotations

from dagger import function, object_type
from dagger_clients.core import Container, Directory, Workspace, core
from dagger_clients.greetings import greetings


@object_type
class MyPyMod:
    source: Directory
    base_image_address: str

    @classmethod
    def create(
        cls,
        ws: Workspace,
        base_image_address: str = "alpine:3.24",
    ) -> MyPyMod:
        return cls(
            source=ws.directory(
                "/",
                exclude=[
                    "**/.dagger",
                    "**/.git",
                ],
                gitignore=True,
            ),
            base_image_address=base_image_address,
        )

    @function
    def container(self) -> Container:
        """A container with the workspace source, ready to build."""
        return (
            core()
            .container()
            .from_(self.base_image_address)
            .with_directory("/src", self.source)
            .with_workdir("/src")
        )

    @function
    async def say_hello(self, name: str) -> str:
      msg = await greetings().hello(name)
      return await self.container().with_exec(["echo", msg]).combined_output()
