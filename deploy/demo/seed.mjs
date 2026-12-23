import 'reflect-metadata'
import { Ignitor } from '@adonisjs/core/ignitor'
import { readFile } from 'node:fs/promises'

const mounts = await readFile('/proc/mounts', 'utf8')
if (process.env.DB_DATABASE !== 'demo.sqlite3' || !mounts.includes(' /app/tmp tmpfs ')) {
  throw new Error('Demo fixtures require the disposable demo tmpfs')
}
const root = new URL('./', import.meta.url)
const app = new Ignitor(root, { importer: (path) => import(path) }).createApp('console')
app.booting(() => import('#start/env'))
await app.init()
await app.boot()
try {
  const { default: db } = await import('@adonisjs/lucid/services/db')
  const { default: User } = await import('#models/user')
  const { default: Workspace } = await import('#models/workspace')
  const { default: WorkspaceMember } = await import('#models/workspace_member')
  const { default: Channel } = await import('#models/channel')
  const { default: Message } = await import('#models/message')
  await db.transaction(async (client) => {
    const options = { client }
    const people = []
    for (const nickname of ['Alex', 'Sam']) {
      const email = nickname.toLowerCase() + '@example.com'
      const password = 'PidanChat-Demo-42!'
      people.push(await User.create({ nickname, email, password, unverifiedEmail: null }, options))
    }
    const [owner, member] = people
    const workspace = await Workspace.create(
      { name: 'Demo Lounge', slug: 'demo-lounge', ownerId: owner.id },
      options
    )
    const workspaceId = workspace.id
    await WorkspaceMember.create({ workspaceId, userId: owner.id, role: 'owner' }, options)
    await WorkspaceMember.create({ workspaceId, userId: member.id, role: 'member' }, options)
    const channel = await Channel.create(
      { workspaceId, name: 'general', createdById: owner.id },
      options
    )
    await Message.create({
      channelId: channel.id,
      senderId: owner.id,
      content: 'Welcome! Everyone shares this demo. Keep personal details out of chat. Sign in again after the hourly reset.',
    }, options)
  })
} finally {
  await app.terminate()
}
