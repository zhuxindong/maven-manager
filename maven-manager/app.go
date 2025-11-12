package main

import (
	"context"
	"encoding/xml"
	"io/ioutil"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx     context.Context
	configs []Config
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Initialize with an empty list
	a.configs = []Config{}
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
}

// DeleteConfig deletes a Maven configuration file
func (a *App) DeleteConfig(path string) {
	for i, config := range a.configs {
		if config.Path == path {
			a.configs = append(a.configs[:i], a.configs[i+1:]...)
			break
		}
	}
}

// GetConfigContent returns the parsed content of a configuration file
func (a *App) GetConfigContent(path string) (*MavenSettings, error) {
	content, err := ioutil.ReadFile(path)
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
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// SaveConfigFileContent saves the given content to the file at the given path
func (a *App) SaveConfigFileContent(path string, content string) error {
	return ioutil.WriteFile(path, []byte(content), 0644)
}

// ValidateConfig checks if a configuration file is valid XML
func (a *App) ValidateConfig(path string) (bool, error) {
	content, err := ioutil.ReadFile(path)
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
