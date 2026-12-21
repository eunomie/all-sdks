import { dag as core, Workspace, Directory, Container } from "@dagger.io/core"
import { object, func } from "@dagger.io/module"
import { greetings } from "@dagger.io/greetings"

@object()
export class MyTsMod {
  /** Image the build runs on. */
  @func()
  baseImageAddress: string

  source: Directory

  constructor(
    ws: Workspace,
    baseImageAddress = "alpine:3.21",
  ) {
    this.source = ws.directory("/", {
      exclude: ["**/node_modules", "**/.git", "**/dist", "**/.dagger"],
    })
    this.baseImageAddress = baseImageAddress
  }

  /** A container with the source mounted, ready to build on. */
  @func()
  container(): Container {
    return core
      .container()
      .from(this.baseImageAddress)
      .withDirectory("/src", this.source)
      .withWorkdir("/src")
  }

  @func()
  async sayHello(name: string): string {
    let msg = await greetings().hello(name)
    return this
      .container()
      .withExec(["echo", msg])
      .combinedOutput()
  }
}
