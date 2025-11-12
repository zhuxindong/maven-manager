import './style.css';
import { GetConfigs, AddConfig, DeleteConfig, GetConfigContent, GetConfigFileContentAsString, SaveConfigFileContent, ValidateConfig, OpenFile, LoadDefaultConfig } from '../wailsjs/go/main/App';

// DOM Elements
const addConfigBtn = document.getElementById('add-config-btn');
const loadDefaultConfigBtn = document.getElementById('load-default-config-btn');
const configList = document.getElementById('config-list');
const configDetails = document.getElementById('config-details');
const modal = document.getElementById('file-content-modal');
const modalContentTextarea = document.getElementById('file-content-textarea');
const closeModalBtn = document.querySelector('.close-btn');
const saveContentBtn = document.getElementById('save-content-btn');
let currentEditingPath = null;

// Event Listeners
addConfigBtn.addEventListener('click', () => {
    OpenFile().then(path => {
        if (path) {
            AddConfig(path).then(() => {
                refreshConfigList(true); // Pass true to select the last item
            });
        }
    }).catch(err => {
        console.error("Error selecting file:", err);
    });
});

loadDefaultConfigBtn.addEventListener('click', () => {
    LoadDefaultConfig().then(path => {
        alert(`成功加载默认配置: ${path}`);
        refreshConfigList(true);
    }).catch(err => {
        alert(`加载默认配置失败: ${err}`);
    });
});

closeModalBtn.addEventListener('click', () => {
    modal.style.display = 'none';
});

window.addEventListener('click', (event) => {
    if (event.target == modal) {
        modal.style.display = 'none';
    }
});

saveContentBtn.addEventListener('click', () => {
    if (currentEditingPath) {
        const newContent = modalContentTextarea.value;
        SaveConfigFileContent(currentEditingPath, newContent).then(() => {
            modal.style.display = 'none';
            refreshConfigList(); // Refresh to show updated inline details
        }).catch(err => {
            alert(`保存文件出错: ${err}`);
        });
    }
});

// Functions
function renderConfigList(configs) {
    configList.innerHTML = '';
    configs.forEach(async (config) => {
        const configItem = document.createElement('div');
        configItem.classList.add('config-item');

        let detailsHtml = '<p>加载中...</p>';
        configItem.innerHTML = `
            <div class="config-info">
                <h3>${config.name}</h3>
                <p>${config.path}</p>
                <div class="config-details-inline">
                    ${detailsHtml}
                </div>
            </div>
            <div class="config-actions">
                <button class="primary edit-btn">编辑</button>
                <button class="encrypt-btn">一键加密</button>
                <button class="delete-btn">删除</button>
            </div>
        `;

        const detailsContainer = configItem.querySelector('.config-details-inline');

        try {
            const settings = await GetConfigContent(config.path);
            detailsHtml = ''; // Clear loading message

            if (settings) {
                if (settings.LocalRepo) {
                    detailsHtml += `<strong>本地仓库:</strong><p>${settings.LocalRepo}</p>`;
                }
                if (settings.Mirrors && settings.Mirrors.length > 0) {
                    detailsHtml += '<strong>镜像:</strong>';
                    detailsHtml += `<p>${settings.Mirrors[0].Id} - ${settings.Mirrors[0].Url}</p>`;
                }
            } else {
                detailsHtml = '<p>无法解析配置文件。</p>';
            }
            detailsContainer.innerHTML = detailsHtml;
        } catch (err) {
            detailsContainer.innerHTML = `<p style="color: red;">Error: ${err}</p>`;
        }

        const deleteBtn = configItem.querySelector('.delete-btn');
        deleteBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            DeleteConfig(config.path).then(() => refreshConfigList());
        });

        const editBtn = configItem.querySelector('.edit-btn');
        editBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            currentEditingPath = config.path;
            GetConfigFileContentAsString(config.path).then(content => {
                modalContentTextarea.value = content;
                modal.style.display = 'block';
            }).catch(err => {
                alert(`加载文件内容出错: ${err}`);
            });
        });

        const encryptBtn = configItem.querySelector('.encrypt-btn');
        encryptBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            alert('一键加密功能待实现');
        });

        configList.appendChild(configItem);
    });
}

function refreshConfigList(selectLast = false) {
    GetConfigs().then(configs => {
        renderConfigList(configs);
        if (selectLast && configList.lastChild) {
            configList.lastChild.click();
        }
    });
}

// Initial Load
refreshConfigList();