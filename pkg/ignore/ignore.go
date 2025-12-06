package ignore

import (
	"os"
	"path/filepath"
)

// Exists 檢查 .gitignore 是否存在
func Exists(path string) bool {
	ignorePath := filepath.Join(path, ".gitignore")
	_, err := os.Stat(ignorePath)
	return err == nil
}

// Generate 根據專案類型生成 .gitignore
func Generate(path, projectType string) error {
	content := getTemplate(projectType)
	ignorePath := filepath.Join(path, ".gitignore")
	return os.WriteFile(ignorePath, []byte(content), 0644)
}

// getTemplate 取得對應專案類型的 .gitignore 模板
func getTemplate(projectType string) string {
	templates := map[string]string{
		"python": pythonTemplate,
		"node":   nodeTemplate,
		"go":     goTemplate,
		"java":   javaTemplate,
		"unity":  unityTemplate,
		"general": generalTemplate,
	}

	if template, ok := templates[projectType]; ok {
		return template
	}
	return generalTemplate
}

const pythonTemplate = `# Byte-compiled / optimized / DLL files
__pycache__/
*.py[cod]
*$py.class

# Virtual environments
venv/
env/
.venv/
ENV/

# Distribution / packaging
dist/
build/
*.egg-info/
*.egg

# IDE
.idea/
.vscode/
*.swp
*.swo

# Jupyter
.ipynb_checkpoints/

# Testing
.pytest_cache/
.coverage
htmlcov/

# Environment variables
.env
.env.local

# OS
.DS_Store
Thumbs.db
`

const nodeTemplate = `# Dependencies
node_modules/
package-lock.json
yarn.lock
pnpm-lock.yaml

# Build
dist/
build/
.next/
out/

# IDE
.idea/
.vscode/
*.swp
*.swo

# Environment variables
.env
.env.local
.env.*.local

# Logs
logs/
*.log
npm-debug.log*

# Testing
coverage/

# OS
.DS_Store
Thumbs.db
`

const goTemplate = `# Binaries
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output of go build
/bin/
/dist/

# Go workspace file
go.work

# IDE
.idea/
.vscode/
*.swp
*.swo

# Vendor
vendor/

# Environment variables
.env

# OS
.DS_Store
Thumbs.db
`

const javaTemplate = `# Compiled class files
*.class

# Log files
*.log

# Package files
*.jar
*.war
*.nar
*.ear
*.zip
*.tar.gz

# Maven
target/
pom.xml.tag
pom.xml.releaseBackup
pom.xml.versionsBackup

# Gradle
.gradle/
build/

# IDE
.idea/
*.iml
.vscode/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db
`

const unityTemplate = `# Unity generated
[Ll]ibrary/
[Tt]emp/
[Oo]bj/
[Bb]uild/
[Bb]uilds/
[Ll]ogs/
[Mm]emoryCaptures/

# Asset meta data
*.pidb.meta
*.pdb.meta
*.mdb.meta

# Unity3D generated
*.csproj
*.unityproj
*.sln
*.suo
*.tmp
*.user
*.userprefs
*.pidb
*.booproj
*.svd
*.pdb
*.mdb
*.opendb
*.VC.db

# Crashlytics
crashlytics-build.properties
sysinfo.txt

# IDE
.idea/
.vscode/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db
`

const generalTemplate = `# IDE
.idea/
.vscode/
*.swp
*.swo
*.sublime-workspace
*.sublime-project

# OS
.DS_Store
.DS_Store?
._*
.Spotlight-V100
.Trashes
ehthumbs.db
Thumbs.db

# Logs
*.log
logs/

# Environment variables
.env
.env.local
.env.*.local

# Build output
dist/
build/
out/
bin/

# Temporary files
*.tmp
*.temp
*.bak
*~
`
