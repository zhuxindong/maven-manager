package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	configs    []Config
	configFile string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.loadConfigsFromFile()
}

// Config represents a Maven configuration file
type Config struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// MavenSettings represents the structure of settings.xml
type MavenSettings struct {
	XMLName        xml.Name  `xml:"settings"`
	LocalRepo      string    `xml:"localRepository"`
	Mirrors        []Mirror  `xml:"mirrors>mirror"`
	Servers        []Server  `xml:"servers>server"`
	Profiles       []Profile `xml:"profiles>profile"`
	ActiveProfiles []string  `xml:"activeProfiles>activeProfile"`
}

type Mirror struct {
	Id       string `xml:"id"`
	Name     string `xml:"name"`
	Url      string `xml:"url"`
	MirrorOf string `xml:"mirrorOf"`
}

type Server struct {
	Id       string `xml:"id"`
	Username string `xml:"username"`
	Password string `xml:"password"`
}

type Profile struct {
	Id           string       `xml:"id"`
	Activation   Activation   `xml:"activation"`
	Properties   Properties   `xml:"properties"`
	Repositories []Repository `xml:"repositories>repository"`
}

type Activation struct {
	ActiveByDefault bool   `xml:"activeByDefault"`
	Jdk             string `xml:"jdk"`
}

type Properties map[string]string

func (p *Properties) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	*p = Properties{}
	for {
		token, err := d.Token()
		if err != nil {
			return err
		}
		switch el := token.(type) {
		case xml.StartElement:
			var value string
			if err := d.DecodeElement(&value, &el); err != nil {
				return err
			}
			(*p)[el.Name.Local] = value
		case xml.EndElement:
			if el.Name == start.Name {
				return nil
			}
		}
	}
}

type Repository struct {
	Id   string `xml:"id"`
	Name string `xml:"name"`
	Url  string `xml:"url"`
}

// GetConfigs returns a list of Maven configuration files
func (a *App) GetConfigs() []Config {
	return a.configs
}

// AddConfig adds a new Maven configuration file
func (a *App) AddConfig(path string) {
	// TODO: Add proper error handling and validation
	// For now, just extract the file name from the path
	// and add it to the list.
	fileName := filepath.Base(path)
	a.configs = append(a.configs, Config{Name: fileName, Path: path})
	a.saveConfigsToFile()
}

// DeleteConfig deletes a Maven configuration file
func (a *App) DeleteConfig(path string) {
	for i, config := range a.configs {
		if config.Path == path {
			a.configs = append(a.configs[:i], a.configs[i+1:]...)
			a.saveConfigsToFile()
			break
		}
	}
}

// GetConfigContent returns the parsed content of a configuration file
func (a *App) GetConfigContent(path string) (*MavenSettings, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var settings MavenSettings
	err = xml.Unmarshal(content, &settings)
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

// GetConfigFileContentAsString returns the raw string content of a file
func (a *App) GetConfigFileContentAsString(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// SaveConfigFileContent saves the given content to the file at the given path
func (a *App) SaveConfigFileContent(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

// ValidateConfig checks if a configuration file is valid XML
func (a *App) ValidateConfig(path string) (bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return xml.Unmarshal(content, new(interface{})) == nil, nil
}

// OpenFile opens a file dialog to select a file
func (a *App) OpenFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择 Maven 配置文件",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "XML Files (*.xml)",
				Pattern:     "*.xml",
			},
		},
	})
}

// LoadDefaultConfig tries to load the default Maven settings.xml file
func (a *App) LoadDefaultConfig() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	// The path is the same for Windows, Linux, and macOS.
	// os.UserHomeDir() correctly resolves to C:\Users\username on Windows
	// and /home/username on Linux.
	defaultPath := filepath.Join(homeDir, ".m2", "settings.xml")

	// Check if the file exists
	if _, err := os.Stat(defaultPath); os.IsNotExist(err) {
		return "", err
	}

	// Check if the config is already in the list
	for _, config := range a.configs {
		if config.Path == defaultPath {
			// Already exists, no need to add again
			return defaultPath, nil
		}
	}

	// If not in the list, add it
	fileName := filepath.Base(defaultPath)
	a.configs = append(a.configs, Config{Name: fileName, Path: defaultPath})
	a.saveConfigsToFile()

	return defaultPath, nil
}

func (a *App) getConfigFilePath() string {
	if a.configFile != "" {
		return a.configFile
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	appConfigDir := filepath.Join(configDir, "maven-manager")
	if _, err := os.Stat(appConfigDir); os.IsNotExist(err) {
		os.MkdirAll(appConfigDir, os.ModePerm)
	}
	a.configFile = filepath.Join(appConfigDir, "maven-manager.json")
	return a.configFile
}

func (a *App) loadConfigsFromFile() {
	configFile := a.getConfigFilePath()
	data, err := os.ReadFile(configFile)
	if err != nil {
		// If file doesn't exist, just start with an empty list
		if os.IsNotExist(err) {
			a.configs = []Config{}
			return
		}
		log.Printf("Error loading config file: %v", err)
		a.configs = []Config{} // Start with empty list on error
		return
	}
	err = json.Unmarshal(data, &a.configs)
	if err != nil {
		log.Printf("Error unmarshalling config file: %v", err)
		a.configs = []Config{} // Start with empty list on error
	}
}

func (a *App) saveConfigsToFile() {
	configFile := a.getConfigFilePath()
	data, err := json.MarshalIndent(a.configs, "", "  ")
	if err != nil {
		log.Printf("Error marshalling config: %v", err)
		return
	}
	err = os.WriteFile(configFile, data, 0644)
	if err != nil {
		log.Printf("Error writing config file: %v", err)
	}
}
