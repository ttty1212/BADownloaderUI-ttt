<template>
    <FramePage title="列表编辑">
        <var-space justify="center">                
            <var-button type="primary" @click="tidyAndRefreshList" size="large"><var-icon name="refresh" />整理并刷新列表</var-button>
            <var-button type="primary" @click="saveListTo" size="large"><var-icon name="share" />导出列表文件</var-button>
        </var-space>
    </FramePage>
    <AdditionCard v-if="CardStatus.ShowList">

        <li v-for="(video, index) in videoList.List" style="list-style-type: none;">
            <var-card :title="video.title" :src="video.Meta.cover" layout="row" image-width="250px" outlines v-if="!video.delete" style="margin-bottom: 20px;">
                <template #description>
                    <var-divider />
                    <div style="margin: 0 10px;">
                        <var-chip plain type="info" style="margin-bottom: 5px;">歌曲名称：{{ video.Meta.song_name }}</var-chip>
                        <var-chip plain type="info" style="margin-bottom: 5px;">歌曲作者：{{ video.Meta.author }}</var-chip>
                        <var-chip plain type="primary" style="margin-bottom: 5px;" v-if="video.fav_title">收藏夹：{{ video.fav_title }}</var-chip>
                        <var-chip plain type="primary" style="margin-bottom: 5px;" v-if="video.fav_order">序数：{{ video.fav_order }}</var-chip>
                        <var-chip plain :type="statusType(video)" style="margin-bottom: 5px;" v-if="statusLabel(video)">{{ statusLabel(video) }}</var-chip>
                        <var-chip plain type="warning" style="margin-bottom: 5px;" v-if="video.tags_warning">标签获取失败</var-chip>
                    </div>
                </template>

                <template #extra>
                    <div style="display: flex; align-items: center;">
                        <var-button type="warning" size="large" @click="openFavoriteUpdate(video)" style="margin-right: 10px;" v-if="video.fav_id">更新歌单</var-button>
                        <var-button type="danger" size="large" round @click="setDeleteState(index)" style="margin-right: 10px;"> <var-icon name="delete" /> </var-button>
                        <var-button type="primary" @click="openRightPanel(index)">编辑</var-button>
                    </div>
                </template>
            </var-card>

            
            <var-card :title="video.title" outlines style="margin-bottom: 20px; height: 187px;" v-if="video.delete">
                <template #description>
                    <div style="display: flex; justify-content: center;">
                        
                    <h3>已设为删除</h3>
                    </div>
                </template>
                <template #extra>
                    <div style="display: flex; align-items: center;">
                        <var-button type="success" @click="setDeleteState(index)" style="margin-right: 10px;"> <var-icon name="history" />  恢复 </var-button>
                        <var-button type="primary" disabled>编辑</var-button>
                    </div>
                </template>
            </var-card>
        </li>
    </AdditionCard>

    <var-popup position="right" v-model:show="CardStatus.RightPanel" :overlay-style="{backgroundColor: 'rgba(0, 0, 0, 0.2)'}" style=" height: 75%; right: 35px; top: auto; bottom: 35px; border-radius: 8px;">
        <div class="popup-example-block">
            <h3>元数据编辑</h3>
            <div>
                <var-cell><var-input variant="outlined" placeholder="曲名" size="small" v-model="CardStatus.Meta.song_name"/></var-cell>
                <var-cell><var-input variant="outlined" placeholder="歌手（单作者）" size="small" v-model="CardStatus.Meta.author"/></var-cell>
                <var-cell><var-input variant="outlined" placeholder="作者列表，用 / 分隔" size="small" v-model="CardStatus.Meta.authorsText"/></var-cell>
                <var-cell><var-input variant="outlined" placeholder="简介" size="small" textarea v-model="CardStatus.Meta.desc"/></var-cell>
                <var-cell><var-input variant="outlined" placeholder="标签，用 ; 分隔" size="small" v-model="CardStatus.Meta.tagsText"/></var-cell>
                <var-cell><var-input variant="outlined" placeholder="BV 号" size="small" v-model="CardStatus.Bvid"/></var-cell>
                <var-cell>
                    <span style="font-size: 12px; color: var(--color-on-surface-variant);">修改歌手会清除隐藏的作者 UID 与分工标签</span>
                </var-cell>
            </div>
        </div>
        <var-space style="position: absolute; right: 20px; bottom: 20px;">
            <var-button type="primary" :loading="CardStatus.ConfirmBtnLoadig" loading-type="wave" @click="saveVideoMeta">保存</var-button>
        </var-space>
    </var-popup>

</template>

<script setup>
import FramePage from '../modules/frame_page.vue'
import AdditionCard from '../modules/addition_card.vue'
import { reactive, computed, watch, ref } from 'vue'
import { LoadVideoList, SaveVideoList, TidyVideoList, SaveVideoListTo, PreviewFavoriteUpdate, SyncFavorite, GetPlaylistUpdateEnabled } from '../../../wailsjs/go/main/App'
import { EventsOn } from '../../../wailsjs/runtime'
import { Snackbar, LoadingBar, Dialog } from '@varlet/ui'

const videoList = ref([])

const CardStatus = reactive({
    RightPanel: false,
    ShowList: false,
    // RightPanelEdit: true,
    ListIndex: 0,
    Bvid: "",
    OriginalBvid: "",
    Meta: reactive({
        song_name: "",
        author: "",
        original_author: "",
        authorsText: "",
        desc: "",
        tagsText: "",
    })
})

const props = defineProps(['parms', 'status'])
const emit = defineEmits(['update:parms', 'update:status', 'refresh'])
const parms = computed({
    get() {
        return props.parms
    },
    set(parms) {
        emit('update:parms', parms)
    }
})

const status = computed({
    get() {
        return props.status
    },
    set(status) {
        emit('update:status', status)
    }
})

EventsOn('refreshVideoList', () => {
    loadVideoList();
})

// 另存列表
function saveListTo() {
    Dialog('清理删除项并导出列表？').then(result => {
        if (result == 'confirm') {
            tidyAndRefresh(() => {
                SaveVideoListTo(videoList.value).then(() => {
                    Snackbar.success('导出成功');
                });
            });
        }
        return;
    });
}

// 清理并刷新列表
function tidyAndRefreshList() {
    Dialog('清理删除项并刷新列表？').then(result => {
        if (result == 'confirm') {
            tidyAndRefresh(() => {
                Snackbar.success('刷新成功');
            });
        }
        return;
    });
}

// 清理并刷新列表
function tidyAndRefresh(callback) {
    TidyVideoList(parms.value.videoListPath).then(()=>{    
        loadVideoList();
        emit('refresh');
        callback();
    });
}

// 修改视频删除状态
function setDeleteState(index) {
    videoList.value.List[index].delete = !videoList.value.List[index].delete;
    videoList.value.List[index].status = videoList.value.List[index].delete ? "excluded" : "active";
    SaveVideoList(videoList.value, parms.value.videoListPath).then(result => {
        if (result != null) {
            Snackbar.error("保存失败" + result);
        } else {
            Snackbar.success("保存成功");
        }
    })
}

// 打开右侧面板
function openRightPanel(index) {
    CardStatus.ListIndex = index;
    const video = videoList.value.List[index];
    CardStatus.Meta.song_name = video.Meta.song_name || "";
    CardStatus.Meta.author = video.Meta.author || "";
    CardStatus.Meta.original_author = video.Meta.author || "";
    CardStatus.Meta.authorsText = (video.Meta.authors || []).join(" / ");
    CardStatus.Meta.desc = video.Meta.desc || "";
    CardStatus.Meta.tagsText = (video.Meta.tags || []).join("; ");
    CardStatus.Bvid = video.bvid || "";
    CardStatus.OriginalBvid = video.bvid || "";
    CardStatus.RightPanel = true;

}

function loadVideoList() {
    LoadVideoList(parms.value.videoListPath).then(result => {
        videoList.value = result;
        CardStatus.ShowList = true;
    })
}

// 保存列表修改
function saveVideoMeta() {
    const video = videoList.value.List[CardStatus.ListIndex];
    video.Meta.song_name = CardStatus.Meta.song_name;
    video.Meta.author = CardStatus.Meta.author;
    video.Meta.desc = CardStatus.Meta.desc;
    video.Meta.tags = CardStatus.Meta.tagsText.split(/[;；,，]/).map(item => item.trim()).filter(Boolean);
    video.Meta.authors = CardStatus.Meta.authorsText.split(/[\/／]/).map(item => item.trim()).filter(Boolean);

    if (CardStatus.Meta.author !== CardStatus.Meta.original_author) {
        video.Meta.up_mid = 0;
        video.Meta.author_mids = [];
        video.Meta.author_roles = [];
        if (video.Meta.authors.length === 0 && CardStatus.Meta.author) {
            video.Meta.authors = [CardStatus.Meta.author];
        }
        Snackbar.warning("已修改歌手，隐藏的作者 UID 与分工已清除");
    }
    if (CardStatus.Bvid && CardStatus.Bvid !== CardStatus.OriginalBvid) {
        video.bvid = CardStatus.Bvid.trim();
    }

    SaveVideoList(videoList.value, parms.value.videoListPath).then(result => {
        if (result != null) {
            Snackbar.error("保存失败" + result);
        } else {
            Snackbar.success("保存成功");
        }
    })

    CardStatus.RightPanel = false;
}

// 状态徽标
function statusLabel(video) {
    switch (video.status) {
        case "excluded":
            return "已排除";
        case "unavailable":
            return "失效";
        case "unknown":
            return "待确认";
        case "source_changed":
            return "换源";
        default:
            return "";
    }
}

function statusType(video) {
    switch (video.status) {
        case "excluded":
            return "info";
        case "unavailable":
            return "danger";
        case "unknown":
            return "warning";
        case "source_changed":
            return "warning";
        default:
            return "primary";
    }
}

// 更新当前收藏夹歌单
async function openFavoriteUpdate(video) {
    if (!video.fav_id) {
        return;
    }
    try {
        const enabled = await GetPlaylistUpdateEnabled();
        if (!enabled) {
            Snackbar.warning("歌单更新功能已关闭");
            return;
        }
        const diff = await PreviewFavoriteUpdate(parms.value.videoListPath, String(video.fav_id));
        if (!diff.exists) {
            Snackbar.warning("该收藏夹暂无歌单文件");
            return;
        }
        const summary = [
            `新增 ${diff.added} 首`,
            `用户移除 ${diff.removed} 首`,
            `换源 ${diff.source_changed} 首`,
            `失效 ${diff.invalid} 首（保留）`,
            `未知 ${diff.unknown} 首（保留）`,
        ].join("\n");
        const choice = await Dialog({
            title: `更新收藏夹：${video.fav_title || ""}`,
            message: summary,
            confirmButtonText: "一键更新",
            cancelButtonText: "取消",
        });
        if (choice !== "confirm") {
            return;
        }
        const result = await SyncFavorite(parms.value.videoListPath, String(video.fav_id));
        Snackbar.success(`更新完成：下载 ${result.downloaded} 首，失败 ${result.failed} 首`);
        loadVideoList();
        emit('refresh');
    } catch (err) {
        Snackbar.error("更新失败：" + (err?.message || err));
    }
}
</script>

<style>
.popup-example-block {
  padding: 24px;
  width: 280px;
}
</style>
