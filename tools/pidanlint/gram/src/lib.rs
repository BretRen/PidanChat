use zed_extension_api as gram;

struct PidanLint;

impl gram::Extension for PidanLint {
    fn new() -> Self {
        Self
    }

    fn language_server_command(
        &mut self,
        _: &gram::LanguageServerId,
        worktree: &gram::Worktree,
    ) -> gram::Result<gram::Command> {
        let command = worktree.which("pidanlint").ok_or_else(|| {
            "Install pidanlint with go install . in tools/pidanlint and add it to PATH".to_string()
        })?;
        Ok(gram::Command {
            command,
            args: vec!["-lsp".into()],
            env: worktree.shell_env(),
        })
    }
}

gram::register_extension!(PidanLint);
