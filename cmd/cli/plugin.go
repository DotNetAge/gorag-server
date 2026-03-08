package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var pluginCmd = &cobra.Command{
	Use:   "plugin",
	Short: "Manage parser plugins",
	Long:  `List, install, uninstall, and reload parser plugins.`,
}

var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed plugins",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("🔌 Installed Plugins:")
		
		// TODO: 实际从 Service Manager 获取插件列表
		// manager.GetRegistry().List()
		
		fmt.Println("   [placeholder] No plugins loaded yet")
		fmt.Println("   Plugins will be auto-loaded from:", pluginDir)
		
		return nil
	},
}

var pluginInstallCmd = &cobra.Command{
	Use:   "install <url>",
	Short: "Install a new plugin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		fmt.Printf("📦 Installing plugin from: %s\n", url)
		
		// TODO: 实际下载和安装插件
		// 1. 下载 .so 文件
		// 2. 验证签名
		// 3. 复制到 plugins 目录
		// 4. 重新加载
		
		fmt.Println("✅ Plugin installed (placeholder)")
		fmt.Println("   Run 'gorag plugin reload' to load the new plugin")
		
		return nil
	},
}

var pluginUninstallCmd = &cobra.Command{
	Use:   "uninstall <name>",
	Short: "Uninstall a plugin",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		fmt.Printf("🗑️  Uninstalling plugin: %s\n", name)
		
		// TODO: 实际删除插件文件
		// 1. 从注册表注销
		// 2. 删除 .so 文件
		// 3. 清理缓存
		
		fmt.Println("✅ Plugin uninstalled (placeholder)")
		
		return nil
	},
}

var pluginReloadCmd = &cobra.Command{
	Use:   "reload",
	Short: "Reload all plugins",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("🔄 Reloading plugins...")
		
		// TODO: 实际重新加载插件
		// manager.ReloadPlugins()
		
		fmt.Println("✅ Plugins reloaded (placeholder)")
		fmt.Println("   Loaded from:", pluginDir)
		
		return nil
	},
}

func init() {
	pluginCmd.AddCommand(pluginListCmd)
	pluginCmd.AddCommand(pluginInstallCmd)
	pluginCmd.AddCommand(pluginUninstallCmd)
	pluginCmd.AddCommand(pluginReloadCmd)
}
