# Git 连接问题诊断与解决方案

## 问题描述

在尝试运行 `wails dev` 时，遇到了以下错误：

```
fatal: unable to access 'https://github.com/jchv/go-win-task/': OpenSSL SSL_read: Connection was reset, errno 10054
```

或者

```
fatal: Authentication failed for 'https://github.com/jchv/go-win-task/'
```

这表明您的机器在尝试通过 HTTPS 访问 GitHub 仓库时遇到了网络连接或身份验证问题。

## 可能的原因

1.  **网络连接问题**：防火墙、代理服务器或不稳定的互联网连接可能会中断与 GitHub 的连接。
2.  **SSL/TLS 问题**：过时的 Git 版本、系统证书或网络中间设备可能会干扰 SSL/TLS 握手。
3.  **身份验证问题**：如果 GitHub 需要身份验证（即使对于公共仓库），您的 Git 凭据可能未正确配置或已过期。
4.  **Git 配置问题**：错误的 Git 全局配置可能会导致连接失败。

## 解决方案

### 1. 检查网络连接

*   **尝试不同的网络**：使用手机热点连接，看看问题是否仍然存在。这有助于确定问题是否与您的本地网络有关。
*   **检查防火墙/杀毒软件**：暂时禁用防火墙或杀毒软件，看看它们是否阻止了 Git 的网络访问。
*   **检查代理设置**：如果您在公司网络或使用代理，请确保 Git 的代理设置正确。
    *   检查 Git 的 HTTP 代理配置：
        ```bash
        git config --global http.proxy
        git config --global https.proxy
        ```
    *   如果配置了错误的代理，请将其清除：
        ```bash
        git config --global --unset http.proxy
        git config --global --unset https.proxy
        ```
    *   如果需要配置代理，请使用以下命令：
        ```bash
        git config --global http.proxy http://proxyuser:proxypwd@proxy.server.com:8080
        git config --global https.proxy https://proxyuser:proxypwd@proxy.server.com:8080
        ```

### 2. 更新 Git 和证书

*   **更新 Git**：确保您使用的是最新版本的 Git。旧版本可能存在已知的网络或 SSL 问题。
    *   下载并安装最新版本的 Git for Windows: https://git-scm.com/download/win
*   **更新系统证书**：确保您的操作系统证书是最新的。Windows Update 通常会处理这个问题。

### 3. 配置 Git 使用 HTTPS 凭据助手或 Personal Access Token (PAT)

*   **使用 Git 凭据助手**：
    *   Windows 通常自带 `wincred` 或 `manager-core` 凭据助手。
    *   检查并设置凭据助手：
        ```bash
        git config --global credential.helper manager-core
        ```
    *   然后，下次 Git 需要凭据时，它会提示您输入。输入您的 GitHub 用户名和 PAT（而不是密码）。

*   **手动配置 Personal Access Token (PAT)**：
    *   在 GitHub 上生成一个新的 PAT：
        1.  登录到您的 GitHub 帐户。
        2.  点击右上角的头像，选择 "Settings"。
        3.  在左侧边栏中，点击 "Developer settings"。
        4.  点击 "Personal access tokens"，然后点击 "Tokens (classic)" 或 "Fine-grained tokens"。
        5.  点击 "Generate new token"，选择适当的权限范围（对于公共仓库，通常 `public_repo` 就足够了，但为了简化，您可以选择 `repo`）。
        6.  生成令牌并复制它。
    *   使用 PAT 配置 Git：
        *   **方法一：修改 URL**：将 Git 仓库的 URL 从 `https://github.com/username/repo.git` 改为 `https://<your_token>@github.com/username/repo.git`。这通常不推荐用于全局配置，但对于特定仓库可以使用 `git remote set-url origin ...`。
        *   **方法二：使用凭据助手**：
            1.  运行 `git config --global credential.helper store`。这会将您的凭据以明文形式存储在磁盘上（`~/.git-credentials`），因此请确保您的计算机是安全的。
            2.  尝试克隆或访问任何 GitHub 仓库。Git 会提示您输入用户名和密码。
            3.  输入您的 GitHub 用户名作为用户名。
            4.  将您刚刚生成的 PAT 粘贴到密码字段中。
            5.  按回车。凭据将被保存。
        *   **方法三：使用 `.netrc` 文件**（较少使用）：
            1.  在您的用户主目录下创建一个名为 `.netrc` 的文件（例如 `C:\Users\YourUsername\.netrc`）。
            2.  在文件中添加以下内容：
                ```
                machine github.com
                login YOUR_GITHUB_USERNAME
                password YOUR_PERSONAL_ACCESS_TOKEN
                ```
            3.  确保该文件的权限设置为仅所有者可读。

### 4. 配置 Git 使用 SSH 而不是 HTTPS

*   这是一种更安全且通常更可靠的方法，因为它不依赖于 HTTPS 代理或证书。
*   **步骤**：
    1.  **生成 SSH 密钥对**（如果还没有）：
        ```bash
        ssh-keygen -t ed25519 -C "your_email@example.com"
        ```
        按提示操作。您可以接受默认文件位置和空密码（如果愿意）。
    2.  **启动 ssh-agent**：
        ```bash
        eval "$(ssh-agent -s)"
        ```
        在 Windows Git Bash 上，这通常是自动的。
    3.  **将 SSH 私钥添加到 ssh-agent**：
        ```bash
        ssh-add ~/.ssh/id_ed25519
        ```
        （如果您的密钥文件名不同，请相应调整）。
    4.  **将 SSH 公钥添加到您的 GitHub 帐户**：
        *   复制公钥内容：
            ```bash
            cat ~/.ssh/id_ed25519.pub
            ```
            （或者在 Windows 上，您可以使用记事本打开 `C:\Users\YourUsername\.ssh\id_ed25519.pub` 文件）。
        *   登录到 GitHub。
        *   点击右上角的头像，选择 "Settings"。
        *   在左侧边栏中，点击 "SSH and GPG keys"。
        *   点击 "New SSH key"。
        *   在 "Title" 字段中，输入一个描述性名称（例如 "My Laptop"）。
        *   在 "Key" 字段中，粘贴您复制的公钥。
        *   点击 "Add SSH key"。
    5.  **配置 Git 使用 SSH**：
        *   **对于现有仓库**：将远程仓库的 URL 从 HTTPS 更改为 SSH。
            ```bash
            git remote set-url origin git@github.com:username/repository.git
            ```
        *   **对于新仓库**：使用 SSH URL 进行克隆。
            ```bash
            git clone git@github.com:username/repository.git
        ```
        *   **（可选）全局配置 Git 使用 SSH**：如果您希望所有 GitHub 交互都使用 SSH，可以配置 Git 将 HTTPS URL 重写为 SSH URL。
            ```bash
            git config --global url."git@github.com:".insteadOf "https://github.com/"
            ```
            **注意**：这会影响所有 Git 操作，因此请确保您已为所有需要访问的 GitHub 仓库设置了 SSH 密钥。

### 5. 临时解决方法（不推荐，有安全风险）

*   **禁用 SSL 验证**（仅用于测试）：
    ```bash
    git config --global http.sslVerify false
    ```
    **警告**：这会使您容易受到中间人攻击。解决根本问题后，请务必重新启用 SSL 验证：
    ```bash
    git config --global http.sslVerify true
    ```

## 验证解决方案

在尝试了上述任何解决方案后，您可以通过以下方式验证连接是否正常：

1.  **尝试克隆一个仓库**：
    ```bash
    git clone https://github.com/githubtraining/hellogitworld.git
    ```
    或者，如果您配置了 SSH：
    ```bash
    git clone git@github.com:githubtraining/hellogitworld.git
    ```
2.  **运行 `go mod tidy`**：
    在您的 `maven-manager` 项目目录中，运行：
    ```bash
    go mod tidy
    ```
    这应该能够成功下载所有依赖项。
3.  **再次运行 `wails dev`**：
    在您的 `maven-manager` 项目目录中，运行：
    ```bash
    wails dev
    ```

## 结论

网络连接和身份验证问题可能很棘手，但通过系统地检查网络、更新软件、正确配置凭据或切换到 SSH，通常可以解决这些问题。从最安全和最推荐的方法（如更新软件和配置 PAT 或 SSH）开始，避免使用禁用 SSL 验证等不安全的临时解决方法。