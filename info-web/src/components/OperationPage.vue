<template>
  <div class="op-page">
    <!-- 背景光斑 -->
    <div class="bg-shapes">
      <div class="shape s1"></div>
      <div class="shape s2"></div>
      <div class="shape s3"></div>
      <div class="grid-overlay"></div>
    </div>

    <div class="op-container">
      <!-- ========== 顶部栏 ========== -->
      <header class="op-header">
        <div class="header-left">
          <div class="logo">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"></path>
              <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"></path>
            </svg>
          </div>
          <div class="title-wrap">
            <h1>{{ activeTab === 'news' ? '新闻资讯管理' : '轮播图管理' }}</h1>
            <p>{{ activeTab === 'news' ? 'News Management Center' : 'Banner Management Center' }}</p>
          </div>
        </div>
        <div class="header-right">
          <div class="user-info" @click.stop="toggleMenu">
            <span class="user-icon">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
                <circle cx="12" cy="7" r="4"></circle>
              </svg>
            </span>
            <span class="user-name">欢迎，{{ username }}</span>
            <svg class="caret" :class="{ rotated: menuOpen }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <polyline points="6 9 12 15 18 9"></polyline>
            </svg>
            <transition name="dropdown">
              <div v-if="menuOpen" class="user-menu" @click.stop>
                <button class="menu-item" type="button" @click="openChangePwd">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                    <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
                  </svg>
                  修改密码
                </button>
                <div class="menu-divider"></div>
                <button class="menu-item danger" type="button" @click="handleLogout">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
                    <polyline points="16 17 21 12 16 7"></polyline>
                    <line x1="21" y1="12" x2="9" y2="12"></line>
                  </svg>
                  退出登录
                </button>
              </div>
            </transition>
          </div>
          <div class="stat-card">
            <span class="stat-num">{{ activeTab === 'news' ? filteredList.length : focusList.length }}</span>
            <span class="stat-label">{{ activeTab === 'news' ? '资讯总数' : '轮播图总数' }}</span>
          </div>
        </div>
      </header>

      <!-- ========== Tab 切换 ========== -->
      <div class="tab-bar">
        <button
          type="button"
          class="tab-btn"
          :class="{ active: activeTab === 'news' }"
          @click="activeTab = 'news'"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"></path>
            <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"></path>
          </svg>
          资讯管理
        </button>
        <button
          type="button"
          class="tab-btn"
          :class="{ active: activeTab === 'focus' }"
          @click="activeTab = 'focus'"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
            <circle cx="8.5" cy="8.5" r="1.5"></circle>
            <polyline points="21 15 16 10 5 21"></polyline>
          </svg>
          轮播图管理
        </button>
      </div>

      <!-- ========== 资讯管理区 ========== -->
      <div v-if="activeTab === 'news'">
      <!-- ========== 工具栏 ========== -->
      <div class="toolbar">
        <div class="search-wrap" :class="{ 'is-focused': searchFocused }">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="11" cy="11" r="8"></circle>
            <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
          </svg>
          <input
            v-model="keyword"
            type="text"
            placeholder="搜索标题 / 摘要"
            @focus="searchFocused = true"
            @blur="searchFocused = false"
          />
        </div>
        <button class="add-btn" type="button" @click="openCreate">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <line x1="12" y1="5" x2="12" y2="19"></line>
            <line x1="5" y1="12" x2="19" y2="12"></line>
          </svg>
          新增资讯
        </button>
      </div>

      <!-- ========== 新闻列表 ========== -->
      <transition name="fade">
        <div v-if="loading" class="empty-state">
          <span class="spinner"></span>
          <p>加载中...</p>
        </div>
        <div v-else-if="filteredList.length" class="news-list">
          <article
            v-for="item in filteredList"
            :key="item.id"
            class="news-card"
          >
            <div class="card-cover" :style="coverStyle(item)">
              <span class="cover-tag">资讯</span>
            </div>
            <div class="card-body">
              <h3 class="card-title" @click="openDetail(item)">{{ item.title }}</h3>
              <p class="card-desc">{{ item.desc || '暂无摘要' }}</p>
              <div class="card-meta">
                <span class="meta-time">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <circle cx="12" cy="12" r="10"></circle>
                    <polyline points="12 6 12 12 16 14"></polyline>
                  </svg>
                  {{ formatTime(item.createdAt) || '未知时间' }}
                </span>
              </div>
              <div class="card-actions">
                <button class="act-btn view" type="button" @click="openDetail(item)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
                    <circle cx="12" cy="12" r="3"></circle>
                  </svg>
                  查看
                </button>
                <button class="act-btn edit" type="button" @click="openEdit(item)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M17 3a2.828 2.828 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5L17 3z"></path>
                  </svg>
                  编辑
                </button>
                <button class="act-btn del" type="button" @click="openDelete(item)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <polyline points="3 6 5 6 21 6"></polyline>
                    <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                  </svg>
                  删除
                </button>
              </div>
            </div>
          </article>
        </div>

        <!-- 空状态 -->
        <div v-else class="empty-state">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"></path>
            <path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"></path>
          </svg>
          <p>{{ keyword ? '没有找到匹配的资讯' : '暂无资讯，点击"新增资讯"开始创建' }}</p>
        </div>
      </transition>
      </div><!-- /资讯管理区 -->

      <!-- ========== 轮播图管理区 ========== -->
      <div v-if="activeTab === 'focus'">
        <div class="toolbar">
          <p class="focus-tip">维护首页顶部轮播图，保存后前台立即生效</p>
          <button class="add-btn" type="button" @click="openFocusCreate">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <line x1="12" y1="5" x2="12" y2="19"></line>
              <line x1="5" y1="12" x2="19" y2="12"></line>
            </svg>
            新增轮播图
          </button>
        </div>

        <transition name="fade">
          <div v-if="focusLoading" class="empty-state">
            <span class="spinner"></span>
            <p>加载中...</p>
          </div>
          <div v-else-if="sortedFocusList.length" class="focus-list">
            <div v-for="item in sortedFocusList" :key="item.id" class="focus-card">
              <div class="focus-thumb" :style="focusThumbStyle(item)">
                <span v-if="!item.pic" class="focus-thumb-empty">无图</span>
              </div>
              <div class="focus-info">
                <div class="focus-title-row">
                  <h3 class="focus-title" :title="item.title">{{ item.title }}</h3>
                  <span class="focus-pos">第 {{ item.position || 0 }} 张</span>
                </div>
                <p class="focus-link" :title="item.link || ''">{{ item.link || '未设置跳转链接' }}</p>
              </div>
              <div class="focus-actions">
                <button class="act-btn edit" type="button" @click="openFocusEdit(item)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M17 3a2.828 2.828 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5L17 3z"></path>
                  </svg>
                  编辑
                </button>
                <button class="act-btn del" type="button" @click="openFocusDelete(item)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <polyline points="3 6 5 6 21 6"></polyline>
                    <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                  </svg>
                  删除
                </button>
              </div>
            </div>
          </div>
          <div v-else class="empty-state">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
              <circle cx="8.5" cy="8.5" r="1.5"></circle>
              <polyline points="21 15 16 10 5 21"></polyline>
            </svg>
            <p>暂无轮播图，点击"新增轮播图"开始创建</p>
          </div>
        </transition>
      </div><!-- /轮播图管理区 -->

      <!-- ========== 底部同步提示 ========== -->
      <p class="sync-tip">
        <span class="dot"></span>
        数据与后端数据库实时同步
      </p>
    </div>

    <!-- ========== 新增 / 编辑弹窗 ========== -->
    <transition name="modal">
      <div v-if="formModal.visible" class="modal-mask" @click.self="closeForm">
        <div class="modal-panel form-panel">
          <div class="modal-header">
            <h2>{{ formModal.isEdit ? '编辑资讯' : '新增资讯' }}</h2>
            <button class="modal-close" type="button" @click="closeForm">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>

          <form class="modal-body" @submit.prevent="handleSave">
            <div class="form-field">
              <label for="f-title">标题 <em>*</em></label>
              <input
                id="f-title"
                v-model="form.title"
                type="text"
                maxlength="50"
                placeholder="请输入资讯标题"
                :class="{ 'is-error': errors.title }"
                @input="errors.title = ''"
              />
              <p v-if="errors.title" class="field-error">{{ errors.title }}</p>
            </div>

            <div class="form-field">
              <label for="f-pic">封面图 URL</label>
              <input
                id="f-pic"
                v-model="form.pic"
                type="text"
                placeholder="可选，留空将使用默认封面"
                @input="errors.pic = ''"
              />
              <p v-if="errors.pic" class="field-error">{{ errors.pic }}</p>
            </div>

            <div class="form-field">
              <label for="f-desc">摘要</label>
              <textarea
                id="f-desc"
                v-model="form.desc"
                rows="2"
                maxlength="200"
                placeholder="一句话概括资讯内容（可选）"
                @input="errors.desc = ''"
              ></textarea>
              <p v-if="errors.desc" class="field-error">{{ errors.desc }}</p>
            </div>

            <div class="form-field">
              <label for="f-content">正文 <em>*</em></label>
              <textarea
                id="f-content"
                v-model="form.content"
                rows="5"
                placeholder="请输入资讯正文内容"
                :class="{ 'is-error': errors.content }"
                @input="errors.content = ''"
              ></textarea>
              <p v-if="errors.content" class="field-error">{{ errors.content }}</p>
            </div>

            <div class="form-footer">
              <button class="btn-cancel" type="button" @click="closeForm">取消</button>
              <button class="btn-save" type="submit" :disabled="saving">
                <span v-if="saving" class="spinner"></span>
                {{ saving ? '保存中...' : '保存' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </transition>

    <!-- ========== 详情弹窗 ========== -->
    <transition name="modal">
      <div v-if="detailModal.visible" class="modal-mask" @click.self="detailModal.visible = false">
        <div class="modal-panel detail-panel">
          <div class="modal-header">
            <h2>资讯详情</h2>
            <button class="modal-close" type="button" @click="detailModal.visible = false">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>
          <div v-if="detailModal.item" class="detail-body">
            <div class="detail-cover" :style="coverStyle(detailModal.item)"></div>
            <h3 class="detail-title">{{ detailModal.item.title }}</h3>
            <p class="detail-meta">{{ formatTime(detailModal.item.createdAt) || '未知时间' }}</p>
            <p class="detail-desc">{{ detailModal.item.desc || '暂无摘要' }}</p>
            <div class="detail-content">{{ detailModal.item.content }}</div>
          </div>
        </div>
      </div>
    </transition>

    <!-- ========== 删除确认弹窗 ========== -->
    <transition name="modal">
      <div v-if="deleteModal.visible" class="modal-mask" @click.self="deleteModal.visible = false">
        <div class="modal-panel confirm-panel">
          <div class="confirm-icon">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
              <line x1="12" y1="9" x2="12" y2="13"></line>
              <line x1="12" y1="17" x2="12.01" y2="17"></line>
            </svg>
          </div>
          <h2>确认删除</h2>
          <p>确定要删除资讯「{{ deleteModal.item ? deleteModal.item.title : '' }}」吗？此操作不可撤销。</p>
          <div class="confirm-actions">
            <button class="btn-cancel" type="button" @click="deleteModal.visible = false">取消</button>
            <button class="btn-danger" type="button" :disabled="deleting" @click="handleDelete">
              {{ deleting ? '删除中...' : '确认删除' }}
            </button>
          </div>
        </div>
      </div>
    </transition>

    <!-- ========== 修改密码弹窗 ========== -->
    <transition name="modal">
      <div v-if="pwdModal.visible" class="modal-mask" @click.self="closePwdModal">
        <div class="modal-panel form-panel">
          <div class="modal-header">
            <h2>修改密码</h2>
            <button class="modal-close" type="button" @click="closePwdModal">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>

          <form class="modal-body" @submit.prevent="handleChangePwd">
            <div class="form-field">
              <label for="pwd-new">新密码 <em>*</em></label>
              <input
                id="pwd-new"
                v-model="pwdForm.password"
                :type="pwdShow ? 'text' : 'password'"
                placeholder="请输入新密码（至少6位）"
                autocomplete="new-password"
                :class="{ 'is-error': pwdErrors.password }"
                @input="pwdErrors.password = ''"
              />
              <p v-if="pwdErrors.password" class="field-error">{{ pwdErrors.password }}</p>
            </div>

            <div class="form-field">
              <label for="pwd-confirm">确认新密码 <em>*</em></label>
              <input
                id="pwd-confirm"
                v-model="pwdForm.confirm"
                :type="pwdShow ? 'text' : 'password'"
                placeholder="请再次输入新密码"
                autocomplete="new-password"
                :class="{ 'is-error': pwdErrors.confirm }"
                @input="pwdErrors.confirm = ''"
              />
              <p v-if="pwdErrors.confirm" class="field-error">{{ pwdErrors.confirm }}</p>
            </div>

            <div class="form-footer">
              <button class="btn-cancel" type="button" @click="closePwdModal">取消</button>
              <button class="btn-save" type="submit" :disabled="pwdSaving">
                <span v-if="pwdSaving" class="spinner"></span>
                {{ pwdSaving ? '提交中...' : '确认修改' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </transition>

    <!-- ========== 轮播图新增 / 编辑弹窗 ========== -->
    <transition name="modal">
      <div v-if="focusFormModal.visible" class="modal-mask" @click.self="closeFocusForm">
        <div class="modal-panel form-panel">
          <div class="modal-header">
            <h2>{{ focusFormModal.isEdit ? '编辑轮播图' : '新增轮播图' }}</h2>
            <button class="modal-close" type="button" @click="closeFocusForm">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>

          <form class="modal-body" @submit.prevent="handleFocusSave">
            <div class="form-field">
              <label for="fz-title">标题 <em>*</em></label>
              <input
                id="fz-title"
                v-model="focusForm.title"
                type="text"
                maxlength="50"
                placeholder="请输入轮播图标题"
                :class="{ 'is-error': focusErrors.title }"
                @input="focusErrors.title = ''"
              />
              <p v-if="focusErrors.title" class="field-error">{{ focusErrors.title }}</p>
            </div>

            <div class="form-field">
              <label for="fz-pic">图片 URL <em>*</em></label>
              <input
                id="fz-pic"
                v-model="focusForm.pic"
                type="text"
                placeholder="请输入图片地址（http(s):// 开头）"
                :class="{ 'is-error': focusErrors.pic }"
                @input="focusErrors.pic = ''"
              />
              <p v-if="focusErrors.pic" class="field-error">{{ focusErrors.pic }}</p>
              <div v-if="focusForm.pic" class="pic-preview">
                <img :src="focusForm.pic" alt="预览" @error="previewFailed = true" @load="previewFailed = false" />
                <span v-if="previewFailed" class="pic-preview-fail">图片加载失败，请检查 URL</span>
              </div>
            </div>

            <div class="form-field">
              <label for="fz-link">跳转链接</label>
              <input
                id="fz-link"
                v-model="focusForm.link"
                type="text"
                placeholder="点击轮播图跳转的地址（可选）"
                :class="{ 'is-error': focusErrors.link }"
                @input="focusErrors.link = ''"
              />
              <p v-if="focusErrors.link" class="field-error">{{ focusErrors.link }}</p>
            </div>

            <div class="form-field">
              <label for="fz-position">排序</label>
              <input
                id="fz-position"
                v-model="focusForm.position"
                type="number"
                min="0"
                placeholder="数字越小越靠前（可选）"
                :class="{ 'is-error': focusErrors.position }"
                @input="focusErrors.position = ''"
              />
              <p v-if="focusErrors.position" class="field-error">{{ focusErrors.position }}</p>
            </div>

            <div class="form-footer">
              <button class="btn-cancel" type="button" @click="closeFocusForm">取消</button>
              <button class="btn-save" type="submit" :disabled="focusSaving">
                <span v-if="focusSaving" class="spinner"></span>
                {{ focusSaving ? '保存中...' : '保存' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </transition>

    <!-- ========== 轮播图删除确认弹窗 ========== -->
    <transition name="modal">
      <div v-if="focusDeleteModal.visible" class="modal-mask" @click.self="focusDeleteModal.visible = false">
        <div class="modal-panel confirm-panel">
          <div class="confirm-icon">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
              <line x1="12" y1="9" x2="12" y2="13"></line>
              <line x1="12" y1="17" x2="12.01" y2="17"></line>
            </svg>
          </div>
          <h2>确认删除</h2>
          <p>确定要删除轮播图「{{ focusDeleteModal.item ? focusDeleteModal.item.title : '' }}」吗？此操作不可撤销。</p>
          <div class="confirm-actions">
            <button class="btn-cancel" type="button" @click="focusDeleteModal.visible = false">取消</button>
            <button class="btn-danger" type="button" :disabled="focusDeleting" @click="handleFocusDelete">
              {{ focusDeleting ? '删除中...' : '确认删除' }}
            </button>
          </div>
        </div>
      </div>
    </transition>

    <!-- ========== 轻提示 ========== -->
    <transition name="fade">
      <div v-if="toast.visible" class="toast" :class="toast.type">
        <svg v-if="toast.type === 'success'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path>
          <polyline points="22 4 12 14.01 9 11.01"></polyline>
        </svg>
        <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="12" y1="8" x2="12" y2="12"></line>
          <line x1="12" y1="16" x2="12.01" y2="16"></line>
        </svg>
        <span>{{ toast.msg }}</span>
      </div>
    </transition>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { getArticleList, addArticle, editArticle, delArticle } from '@/api/article'
import { getFocusList, addFocus, editFocus, delFocus } from '@/api/focus'
import { changePassword } from '@/api/user'
import { getUsername, getAccount, clearLogin } from '@/utils/auth'

const router = useRouter()

// ========== 当前登录用户 ==========
const username = getUsername() || '游客'

// ========== Tab 切换（资讯 / 轮播图） ==========
const activeTab = ref('news')

// ========== 文章数据（来自后端接口） ==========
const newsList = ref([])
const loading = ref(false)

async function loadList() {
  loading.value = true
  try {
    const res = await getArticleList()
    if (res && res.success) {
      newsList.value = (res.data && res.data.list) || []
    } else {
      showToast((res && res.message) || '资讯加载失败', 'error')
    }
  } catch (e) {
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    loading.value = false
  }
}

// ========== 搜索 ==========
const keyword = ref('')
const searchFocused = ref(false)

const filteredList = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return newsList.value
  return newsList.value.filter(
    item => item.title.toLowerCase().includes(kw) || (item.desc || '').toLowerCase().includes(kw)
  )
})

// ========== 封面：有图用图，无图用渐变色 ==========
const COVER_GRADIENTS = [
  'linear-gradient(135deg, #00e5ff, #7c3aed)',
  'linear-gradient(135deg, #7c3aed, #ec4899)',
  'linear-gradient(135deg, #f59e0b, #ef4444)',
  'linear-gradient(135deg, #10b981, #00e5ff)',
  'linear-gradient(135deg, #ec4899, #f59e0b)'
]

function coverStyle(item) {
  if (item.pic) return { backgroundImage: `url(${item.pic})`, backgroundSize: 'cover', backgroundPosition: 'center' }
  const g = COVER_GRADIENTS[(item.id || 0) % COVER_GRADIENTS.length]
  return {
    background: g,
    backgroundSize: 'cover',
    backgroundPosition: 'center'
  }
}

// ========== 新增 / 编辑 ==========
const formModal = reactive({
  visible: false,
  isEdit: false,
  editingId: null
})

const form = reactive({
  title: '',
  pic: '',
  desc: '',
  content: ''
})

const errors = reactive({
  title: '',
  pic: '',
  desc: '',
  content: ''
})

const saving = ref(false)

function resetForm() {
  form.title = ''
  form.pic = ''
  form.desc = ''
  form.content = ''
  errors.title = ''
  errors.pic = ''
  errors.desc = ''
  errors.content = ''
}

function openCreate() {
  resetForm()
  formModal.isEdit = false
  formModal.editingId = null
  formModal.visible = true
}

function openEdit(item) {
  resetForm()
  formModal.isEdit = true
  formModal.editingId = item.id
  form.title = item.title
  form.pic = item.pic || ''
  form.desc = item.desc || ''
  form.content = item.content
  formModal.visible = true
}

function closeForm() {
  if (saving.value) return
  formModal.visible = false
}

function formatTime(t) {
  if (!t) return ''
  const d = new Date(t)
  if (isNaN(d.getTime())) return ''
  const p = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

async function handleSave() {
  if (saving.value) return
  // 校验
  errors.title = form.title.trim() ? '' : '请输入标题'
  errors.pic = form.pic && !/^https?:\/\//.test(form.pic.trim()) ? '图片地址需以 http(s):// 开头' : ''
  errors.desc = form.desc.length > 200 ? '摘要不能超过 200 字' : ''
  errors.content = form.content.trim() ? '' : '请输入正文内容'
  if (errors.title || errors.pic || errors.desc || errors.content) return

  saving.value = true
  const payload = {
    title: form.title.trim(),
    pic: form.pic.trim(),
    desc: form.desc.trim(),
    content: form.content.trim()
  }

  try {
    if (formModal.isEdit) {
      const res = await editArticle({ ...payload, id: formModal.editingId })
      if (res && res.success) {
        const target = newsList.value.find(item => item.id === formModal.editingId)
        if (target) Object.assign(target, payload)
        formModal.visible = false
        showToast('更新成功')
      } else {
        showToast((res && res.message) || '更新失败，请重试', 'error')
      }
    } else {
      const res = await addArticle(payload)
      if (res && res.success) {
        formModal.visible = false
        await loadList()
        showToast('新增成功')
      } else {
        showToast((res && res.message) || '新增失败，请重试', 'error')
      }
    }
  } catch (e) {
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    saving.value = false
  }
}

// ========== 详情 ==========
const detailModal = reactive({
  visible: false,
  item: null
})

function openDetail(item) {
  detailModal.item = item
  detailModal.visible = true
}

// ========== 删除 ==========
const deleteModal = reactive({
  visible: false,
  item: null
})

const deleting = ref(false)

function openDelete(item) {
  deleteModal.item = item
  deleteModal.visible = true
}

async function handleDelete() {
  if (deleting.value || !deleteModal.item) return
  deleting.value = true
  const target = deleteModal.item
  try {
    const res = await delArticle(target.id)
    if (res && res.success) {
      newsList.value = newsList.value.filter(item => item.id !== target.id)
      deleteModal.visible = false
      showToast('删除成功')
    } else {
      deleteModal.visible = false
      showToast((res && res.message) || '删除失败，请重试', 'error')
    }
  } catch (e) {
    deleteModal.visible = false
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    deleting.value = false
  }
}

// ========== 轮播图数据（来自后端接口） ==========
const focusList = ref([])
const focusLoading = ref(false)

async function loadFocusList() {
  focusLoading.value = true
  try {
    const res = await getFocusList()
    if (res && res.success) {
      focusList.value = (res.data && res.data.list) || []
    } else {
      showToast((res && res.message) || '轮播图加载失败', 'error')
    }
  } catch (e) {
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    focusLoading.value = false
  }
}

// 按排序字段（position）升序排列
const sortedFocusList = computed(() => {
  return [...focusList.value].sort((a, b) => (a.position || 0) - (b.position || 0))
})

function focusThumbStyle(item) {
  if (item.pic) {
    return {
      backgroundImage: `url(${item.pic})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center'
    }
  }
  return {
    background: 'linear-gradient(135deg, #00e5ff, #7c3aed)',
    backgroundSize: 'cover',
    backgroundPosition: 'center'
  }
}

// ========== 轮播图新增 / 编辑 ==========
const focusFormModal = reactive({
  visible: false,
  isEdit: false,
  editingId: null
})

const focusForm = reactive({
  title: '',
  pic: '',
  link: '',
  position: 0
})

const focusErrors = reactive({
  title: '',
  pic: '',
  link: '',
  position: ''
})

const previewFailed = ref(false)
const focusSaving = ref(false)

function resetFocusForm() {
  focusForm.title = ''
  focusForm.pic = ''
  focusForm.link = ''
  focusForm.position = 0
  focusErrors.title = ''
  focusErrors.pic = ''
  focusErrors.link = ''
  focusErrors.position = ''
  previewFailed.value = false
}

function openFocusCreate() {
  resetFocusForm()
  focusFormModal.isEdit = false
  focusFormModal.editingId = null
  focusFormModal.visible = true
}

function openFocusEdit(item) {
  resetFocusForm()
  focusFormModal.isEdit = true
  focusFormModal.editingId = item.id
  focusForm.title = item.title
  focusForm.pic = item.pic || ''
  focusForm.link = item.link || ''
  focusForm.position = item.position || 0
  focusFormModal.visible = true
}

function closeFocusForm() {
  if (focusSaving.value) return
  focusFormModal.visible = false
}

async function handleFocusSave() {
  if (focusSaving.value) return
  focusErrors.title = focusForm.title.trim() ? '' : '请输入标题'
  focusErrors.pic = focusForm.pic.trim() ? (/^https?:\/\//.test(focusForm.pic.trim()) ? '' : '图片地址需以 http(s):// 开头') : '请输入图片地址'
  focusErrors.link = focusForm.link.trim() && !/^https?:\/\//.test(focusForm.link.trim()) ? '链接需以 http(s):// 开头' : ''
  focusErrors.position = String(focusForm.position).trim() !== '' && (Number(focusForm.position) < 0 || Number.isNaN(Number(focusForm.position))) ? '排序不能为负数' : ''
  if (focusErrors.title || focusErrors.pic || focusErrors.link || focusErrors.position) return

  focusSaving.value = true
  const payload = {
    title: focusForm.title.trim(),
    pic: focusForm.pic.trim(),
    link: focusForm.link.trim(),
    position: Number(focusForm.position) || 0
  }

  try {
    if (focusFormModal.isEdit) {
      const res = await editFocus({ ...payload, id: focusFormModal.editingId })
      if (res && res.success) {
        const target = focusList.value.find(item => item.id === focusFormModal.editingId)
        if (target) Object.assign(target, payload)
        focusFormModal.visible = false
        showToast('更新成功')
      } else {
        showToast((res && res.message) || '更新失败，请重试', 'error')
      }
    } else {
      const res = await addFocus(payload)
      if (res && res.success) {
        focusFormModal.visible = false
        await loadFocusList()
        showToast('新增成功')
      } else {
        showToast((res && res.message) || '新增失败，请重试', 'error')
      }
    }
  } catch (e) {
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    focusSaving.value = false
  }
}

// ========== 轮播图删除 ==========
const focusDeleteModal = reactive({
  visible: false,
  item: null
})

const focusDeleting = ref(false)

function openFocusDelete(item) {
  focusDeleteModal.item = item
  focusDeleteModal.visible = true
}

async function handleFocusDelete() {
  if (focusDeleting.value || !focusDeleteModal.item) return
  focusDeleting.value = true
  const target = focusDeleteModal.item
  try {
    const res = await delFocus(target.id)
    if (res && res.success) {
      focusList.value = focusList.value.filter(item => item.id !== target.id)
      focusDeleteModal.visible = false
      showToast('删除成功')
    } else {
      focusDeleteModal.visible = false
      showToast((res && res.message) || '删除失败，请重试', 'error')
    }
  } catch (e) {
    focusDeleteModal.visible = false
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    focusDeleting.value = false
  }
}

// ========== 用户菜单（修改密码 / 退出登录） ==========
const menuOpen = ref(false)

function onDocClick() {
  menuOpen.value = false
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  loadList()
  loadFocusList()
})
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))

function toggleMenu() {
  menuOpen.value = !menuOpen.value
}

function handleLogout() {
  clearLogin()
  router.push('/')
}

// ========== 修改密码 ==========
const pwdModal = reactive({ visible: false })
const pwdForm = reactive({ password: '', confirm: '' })
const pwdErrors = reactive({ password: '', confirm: '' })
const pwdSaving = ref(false)
const pwdShow = ref(false)

function resetPwdForm() {
  pwdForm.password = ''
  pwdForm.confirm = ''
  pwdErrors.password = ''
  pwdErrors.confirm = ''
  pwdShow.value = false
}

function openChangePwd() {
  menuOpen.value = false
  resetPwdForm()
  pwdModal.visible = true
}

function closePwdModal() {
  if (pwdSaving.value) return
  pwdModal.visible = false
}

async function handleChangePwd() {
  if (pwdSaving.value) return
  pwdErrors.password = pwdForm.password.length >= 6 ? '' : '新密码至少 6 位'
  pwdErrors.confirm = pwdForm.confirm === pwdForm.password ? '' : '两次输入的密码不一致'
  if (pwdErrors.password || pwdErrors.confirm) return

  pwdSaving.value = true
  try {
    const res = await changePassword({ account: getAccount(), password: pwdForm.password })
    if (res && res.success) {
      pwdModal.visible = false
      showToast('密码修改成功')
    } else {
      showToast((res && res.message) || '修改失败，请重试', 'error')
    }
  } catch (e) {
    showToast('网络异常，请稍后重试', 'error')
  } finally {
    pwdSaving.value = false
  }
}

// ========== 轻提示 ==========
const toast = reactive({ visible: false, type: 'success', msg: '' })
let toastTimer = null

function showToast(msg, type = 'success') {
  toast.msg = msg
  toast.type = type
  toast.visible = true
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toast.visible = false
  }, 2600)
}
</script>

<style scoped>
* {
  box-sizing: border-box;
}

.op-page {
  position: relative;
  min-height: 100vh;
  padding: 32px 20px 60px;
  overflow-x: hidden;
  font-family: 'Avenir', 'Helvetica Neue', Helvetica, Arial, sans-serif;
  background: linear-gradient(135deg, #0f0c29 0%, #302b63 50%, #24243e 100%);
}

/* ========== 背景光斑 ========== */
.bg-shapes {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
}

.shape {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.5;
  animation: float-shape 16s ease-in-out infinite alternate;
}

.s1 {
  width: 420px;
  height: 420px;
  top: -120px;
  left: -100px;
  background: radial-gradient(circle, rgba(0, 229, 255, 0.7), transparent 70%);
}

.s2 {
  width: 380px;
  height: 380px;
  top: 20%;
  right: -140px;
  background: radial-gradient(circle, rgba(124, 58, 237, 0.75), transparent 70%);
  animation-delay: -4s;
}

.s3 {
  width: 460px;
  height: 460px;
  bottom: -180px;
  left: 30%;
  background: radial-gradient(circle, rgba(236, 72, 153, 0.6), transparent 70%);
  animation-delay: -8s;
}

@keyframes float-shape {
  0% {
    transform: translate(0, 0) scale(1);
  }
  100% {
    transform: translate(40px, -50px) scale(1.15);
  }
}

.grid-overlay {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.04) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, 0.9), transparent 75%);
  -webkit-mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, 0.9), transparent 75%);
}

/* ========== 容器 ========== */
.op-container {
  position: relative;
  z-index: 1;
  max-width: 1180px;
  margin: 0 auto;
}

/* ========== 顶部栏 ========== */
.op-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  margin-bottom: 28px;
  animation: header-in 0.8s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes header-in {
  from {
    opacity: 0;
    transform: translateY(-20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.logo {
  width: 54px;
  height: 54px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16px;
  color: #fff;
  background: linear-gradient(135deg, #00e5ff, #7c3aed 55%, #ec4899);
  box-shadow: 0 10px 30px rgba(124, 58, 237, 0.45);
  animation: logo-float 3s ease-in-out infinite;
}

.logo svg {
  width: 26px;
  height: 26px;
}

@keyframes logo-float {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-5px);
  }
}

.title-wrap h1 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  color: #fff;
  letter-spacing: 1px;
}

.title-wrap p {
  margin: 4px 0 0;
  font-size: 12px;
  letter-spacing: 2px;
  color: rgba(255, 255, 255, 0.45);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.user-info {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 14px 7px 8px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(16px);
  cursor: pointer;
  transition: background 0.25s ease, border-color 0.25s ease;
}

.user-info:hover {
  background: rgba(255, 255, 255, 0.1);
  border-color: rgba(0, 229, 255, 0.45);
}

.caret {
  width: 14px;
  height: 14px;
  color: rgba(255, 255, 255, 0.5);
  transition: transform 0.3s ease;
}

.caret.rotated {
  transform: rotate(180deg);
  color: #00e5ff;
}

.user-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  color: #fff;
  background: linear-gradient(135deg, #00e5ff, #7c3aed 55%, #ec4899);
  box-shadow: 0 6px 16px rgba(124, 58, 237, 0.4);
}

.user-icon svg {
  width: 16px;
  height: 16px;
}

.user-name {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.85);
}

/* ========== 用户下拉菜单 ========== */
.user-menu {
  position: absolute;
  top: calc(100% + 10px);
  right: 0;
  min-width: 180px;
  padding: 8px;
  border-radius: 14px;
  background: rgba(30, 27, 58, 0.95);
  border: 1px solid rgba(255, 255, 255, 0.14);
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(20px);
  z-index: 50;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 10px 12px;
  border: none;
  border-radius: 10px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.85);
  background: transparent;
  cursor: pointer;
  transition: all 0.2s ease;
}

.menu-item svg {
  width: 15px;
  height: 15px;
  color: #00e5ff;
}

.menu-item:hover {
  background: rgba(255, 255, 255, 0.08);
  color: #fff;
}

.menu-item.danger {
  color: rgba(255, 143, 163, 0.9);
}

.menu-item.danger svg {
  color: #ff8fa3;
}

.menu-item.danger:hover {
  background: rgba(236, 72, 153, 0.12);
  color: #ff8fa3;
}

.menu-divider {
  height: 1px;
  margin: 6px 8px;
  background: rgba(255, 255, 255, 0.08);
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 0.25s ease, transform 0.25s cubic-bezier(0.16, 1, 0.3, 1);
  transform-origin: top right;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-8px) scale(0.96);
}

/* ========== 轻提示 ========== */
.toast {
  position: fixed;
  left: 50%;
  bottom: 48px;
  z-index: 200;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 22px;
  border-radius: 12px;
  font-size: 14px;
  color: #fff;
  background: rgba(30, 27, 58, 0.95);
  border: 1px solid rgba(255, 255, 255, 0.14);
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.5);
  backdrop-filter: blur(16px);
  transform: translateX(-50%);
}

.toast svg {
  width: 17px;
  height: 17px;
  flex-shrink: 0;
}

.toast.success svg {
  color: #10b981;
}

.toast.error svg {
  color: #ff8fa3;
}

.stat-card {
  min-width: 100px;
  padding: 12px 18px;
  border-radius: 14px;
  text-align: center;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(16px);
}

.stat-num {
  display: block;
  font-size: 22px;
  font-weight: 700;
  color: #00e5ff;
  text-shadow: 0 0 18px rgba(0, 229, 255, 0.5);
}

.stat-label {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
}

/* ========== 工具栏 ========== */
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.search-wrap {
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 240px;
  max-width: 420px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  transition: all 0.3s ease;
}

.search-wrap.is-focused {
  background: rgba(255, 255, 255, 0.1);
  border-color: rgba(0, 229, 255, 0.8);
  box-shadow: 0 0 0 3px rgba(0, 229, 255, 0.15);
}

.search-wrap svg {
  width: 17px;
  height: 17px;
  margin-left: 14px;
  color: rgba(255, 255, 255, 0.4);
  flex-shrink: 0;
}

.search-wrap input {
  flex: 1;
  min-width: 0;
  padding: 12px 14px;
  border: none;
  outline: none;
  background: transparent;
  color: #fff;
  font-size: 14px;
}

.search-wrap input::placeholder {
  color: rgba(255, 255, 255, 0.35);
}

.add-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 22px;
  border: none;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 600;
  color: #fff;
  cursor: pointer;
  background: linear-gradient(120deg, #00e5ff, #7c3aed 50%, #ec4899);
  background-size: 220% 100%;
  background-position: 0% 0%;
  box-shadow: 0 10px 28px rgba(124, 58, 237, 0.4);
  transition: background-position 0.5s ease, transform 0.2s ease, box-shadow 0.3s ease;
}

.add-btn svg {
  width: 16px;
  height: 16px;
}

.add-btn:hover {
  background-position: 100% 0%;
  transform: translateY(-2px);
  box-shadow: 0 14px 34px rgba(124, 58, 237, 0.55);
}

.add-btn:active {
  transform: translateY(0) scale(0.98);
}

/* ========== 新闻列表 ========== */
.news-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 20px;
}

.news-card {
  border-radius: 18px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(20px) saturate(140%);
  -webkit-backdrop-filter: blur(20px) saturate(140%);
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.35);
  transition: transform 0.3s ease, border-color 0.3s ease, box-shadow 0.3s ease;
  animation: card-in 0.6s cubic-bezier(0.16, 1, 0.3, 1) both;
}

.news-card:nth-child(2) {
  animation-delay: 0.08s;
}

.news-card:nth-child(3) {
  animation-delay: 0.16s;
}

.news-card:nth-child(4) {
  animation-delay: 0.24s;
}

@keyframes card-in {
  from {
    opacity: 0;
    transform: translateY(30px) scale(0.97);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.news-card:hover {
  transform: translateY(-6px);
  border-color: rgba(0, 229, 255, 0.4);
  box-shadow: 0 28px 60px rgba(0, 0, 0, 0.5), 0 0 30px rgba(0, 229, 255, 0.08);
}

.card-cover {
  position: relative;
  height: 150px;
}

.cover-tag {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  color: #fff;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(8px);
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.card-body {
  padding: 16px 18px 18px;
}

.card-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.4;
  color: #fff;
  cursor: pointer;
  transition: color 0.3s ease;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-title:hover {
  color: #00e5ff;
}

.card-desc {
  margin: 10px 0 0;
  font-size: 13px;
  line-height: 1.6;
  color: rgba(255, 255, 255, 0.55);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-meta {
  margin-top: 12px;
}

.meta-time {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.4);
}

.meta-time svg {
  width: 14px;
  height: 14px;
}

.card-actions {
  display: flex;
  gap: 8px;
  margin-top: 14px;
}

.act-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 7px 12px;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 9px;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.7);
  background: rgba(255, 255, 255, 0.05);
  cursor: pointer;
  transition: all 0.25s ease;
}

.act-btn svg {
  width: 13px;
  height: 13px;
}

.act-btn.view:hover {
  color: #00e5ff;
  border-color: rgba(0, 229, 255, 0.6);
  background: rgba(0, 229, 255, 0.1);
}

.act-btn.edit:hover {
  color: #7c3aed;
  border-color: rgba(124, 58, 237, 0.6);
  background: rgba(124, 58, 237, 0.1);
}

.act-btn.del:hover {
  color: #ff8fa3;
  border-color: rgba(236, 72, 153, 0.6);
  background: rgba(236, 72, 153, 0.1);
}

/* ========== 空状态 ========== */
.empty-state {
  padding: 80px 20px;
  text-align: center;
  color: rgba(255, 255, 255, 0.4);
}

.empty-state svg {
  width: 56px;
  height: 56px;
  margin-bottom: 16px;
  opacity: 0.4;
}

.empty-state p {
  font-size: 14px;
}

/* ========== 同步提示 ========== */
.sync-tip {
  margin-top: 28px;
  text-align: center;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.35);
}

.sync-tip .dot {
  display: inline-block;
  width: 7px;
  height: 7px;
  margin-right: 6px;
  border-radius: 50%;
  background: #10b981;
  box-shadow: 0 0 8px rgba(16, 185, 129, 0.8);
  vertical-align: middle;
}

/* ========== 弹窗通用 ========== */
.modal-mask {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(10, 8, 25, 0.65);
  backdrop-filter: blur(6px);
}

.modal-panel {
  width: 100%;
  max-width: 520px;
  max-height: 90vh;
  overflow-y: auto;
  border-radius: 20px;
  background: rgba(30, 27, 58, 0.95);
  border: 1px solid rgba(255, 255, 255, 0.14);
  box-shadow: 0 30px 80px rgba(0, 0, 0, 0.6);
  animation: modal-in 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes modal-in {
  from {
    opacity: 0;
    transform: translateY(30px) scale(0.95);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 24px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.modal-header h2 {
  margin: 0;
  font-size: 18px;
  color: #fff;
}

.modal-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 9px;
  color: rgba(255, 255, 255, 0.5);
  background: rgba(255, 255, 255, 0.06);
  cursor: pointer;
  transition: all 0.25s ease;
}

.modal-close:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.14);
}

.modal-close svg {
  width: 15px;
  height: 15px;
}

/* ========== 表单弹窗 ========== */
.modal-body {
  padding: 22px 24px 24px;
}

.form-field {
  margin-bottom: 18px;
}

.form-field label {
  display: block;
  margin-bottom: 7px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.75);
}

.form-field label em {
  color: #ff8fa3;
  font-style: normal;
}

.form-field input,
.form-field textarea {
  width: 100%;
  padding: 12px 14px;
  border-radius: 11px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.06);
  color: #fff;
  font-size: 14px;
  font-family: inherit;
  outline: none;
  resize: vertical;
  transition: all 0.3s ease;
}

.form-field input:focus,
.form-field textarea:focus {
  border-color: rgba(0, 229, 255, 0.8);
  box-shadow: 0 0 0 3px rgba(0, 229, 255, 0.15);
}

.form-field input::placeholder,
.form-field textarea::placeholder {
  color: rgba(255, 255, 255, 0.35);
}

.form-field input.is-error,
.form-field textarea.is-error {
  border-color: rgba(236, 72, 153, 0.8);
  box-shadow: 0 0 0 3px rgba(236, 72, 153, 0.15);
}

.field-error {
  margin: 6px 2px 0;
  font-size: 12px;
  color: #ff8fa3;
}

.form-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 24px;
}

.btn-cancel {
  padding: 11px 24px;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 11px;
  font-size: 14px;
  color: rgba(255, 255, 255, 0.7);
  background: rgba(255, 255, 255, 0.05);
  cursor: pointer;
  transition: all 0.25s ease;
}

.btn-cancel:hover {
  background: rgba(255, 255, 255, 0.12);
}

.btn-save {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 11px 28px;
  border: none;
  border-radius: 11px;
  font-size: 14px;
  font-weight: 600;
  color: #fff;
  cursor: pointer;
  background: linear-gradient(120deg, #00e5ff, #7c3aed);
  box-shadow: 0 8px 22px rgba(124, 58, 237, 0.4);
  transition: transform 0.2s ease, box-shadow 0.3s ease;
}

.btn-save:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 12px 28px rgba(124, 58, 237, 0.55);
}

.btn-save:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.spinner {
  width: 15px;
  height: 15px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* ========== 详情弹窗 ========== */
.detail-panel {
  max-width: 640px;
}

.detail-body {
  padding: 20px 24px 28px;
}

.detail-cover {
  height: 180px;
  border-radius: 14px;
  margin-bottom: 18px;
}

.detail-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: #fff;
  line-height: 1.4;
}

.detail-meta {
  margin: 8px 0 0;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.4);
}

.detail-desc {
  margin: 14px 0 0;
  padding: 12px 14px;
  border-radius: 10px;
  font-size: 13px;
  line-height: 1.6;
  color: rgba(255, 255, 255, 0.6);
  background: rgba(255, 255, 255, 0.05);
  border-left: 3px solid #00e5ff;
}

.detail-content {
  margin-top: 16px;
  font-size: 14px;
  line-height: 1.9;
  color: rgba(255, 255, 255, 0.75);
  white-space: pre-wrap;
}

/* ========== 删除确认 ========== */
.confirm-panel {
  max-width: 400px;
  padding: 32px 30px 28px;
  text-align: center;
}

.confirm-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 56px;
  margin: 0 auto 16px;
  border-radius: 50%;
  color: #ff8fa3;
  background: rgba(236, 72, 153, 0.15);
  border: 1px solid rgba(236, 72, 153, 0.35);
}

.confirm-icon svg {
  width: 26px;
  height: 26px;
}

.confirm-panel h2 {
  margin: 0;
  font-size: 18px;
  color: #fff;
}

.confirm-panel p {
  margin: 12px 0 24px;
  font-size: 13px;
  line-height: 1.7;
  color: rgba(255, 255, 255, 0.6);
}

.confirm-actions {
  display: flex;
  justify-content: center;
  gap: 12px;
}

.btn-danger {
  padding: 11px 26px;
  border: none;
  border-radius: 11px;
  font-size: 14px;
  font-weight: 600;
  color: #fff;
  cursor: pointer;
  background: linear-gradient(120deg, #ec4899, #ef4444);
  box-shadow: 0 8px 22px rgba(236, 72, 153, 0.4);
  transition: transform 0.2s ease, box-shadow 0.3s ease;
}

.btn-danger:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 12px 28px rgba(236, 72, 153, 0.55);
}

.btn-danger:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

/* ========== 过渡 ========== */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.3s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

/* ========== Tab 切换 ========== */
.tab-bar {
  display: flex;
  gap: 10px;
  margin-bottom: 24px;
}

.tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 22px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  font-size: 14px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.65);
  background: rgba(255, 255, 255, 0.05);
  cursor: pointer;
  transition: all 0.3s ease;
}

.tab-btn svg {
  width: 15px;
  height: 15px;
}

.tab-btn:hover:not(.active) {
  color: #fff;
  background: rgba(255, 255, 255, 0.1);
}

.tab-btn.active {
  color: #fff;
  background: linear-gradient(120deg, #00e5ff, #7c3aed);
  border-color: transparent;
  box-shadow: 0 8px 22px rgba(124, 58, 237, 0.4);
}

/* ========== 轮播图管理 ========== */
.focus-tip {
  margin: 0;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.5);
}

.focus-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.focus-card {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 14px;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(20px) saturate(140%);
  -webkit-backdrop-filter: blur(20px) saturate(140%);
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.3);
  transition: transform 0.3s ease, border-color 0.3s ease, box-shadow 0.3s ease;
  animation: card-in 0.6s cubic-bezier(0.16, 1, 0.3, 1) both;
}

.focus-card:hover {
  transform: translateY(-3px);
  border-color: rgba(0, 229, 255, 0.4);
  box-shadow: 0 22px 50px rgba(0, 0, 0, 0.45), 0 0 30px rgba(0, 229, 255, 0.08);
}

.focus-thumb {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 150px;
  height: 84px;
  border-radius: 10px;
  flex-shrink: 0;
  overflow: hidden;
  background: linear-gradient(135deg, #00e5ff, #7c3aed);
}

.focus-thumb-empty {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.8);
}

.focus-info {
  flex: 1;
  min-width: 0;
}

.focus-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.focus-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: #fff;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.focus-pos {
  flex-shrink: 0;
  padding: 3px 10px;
  border-radius: 20px;
  font-size: 11px;
  color: #00e5ff;
  background: rgba(0, 229, 255, 0.12);
  border: 1px solid rgba(0, 229, 255, 0.35);
}

.focus-link {
  margin: 6px 0 0;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.45);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.focus-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

/* 轮播图图片预览 */
.pic-preview {
  position: relative;
  margin-top: 10px;
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.12);
}

.pic-preview img {
  display: block;
  width: 100%;
  max-height: 140px;
  object-fit: cover;
}

.pic-preview-fail {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: #ff8fa3;
  background: rgba(0, 0, 0, 0.6);
}

/* ========== 响应式 ========== */
@media (max-width: 720px) {
  .op-container {
    padding: 0;
  }

  .header-right {
    width: 100%;
  }

  .stat-card {
    flex: 1;
  }

  .news-list {
    grid-template-columns: 1fr;
  }

  .toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .search-wrap {
    max-width: none;
  }

  .tab-bar {
    flex-wrap: wrap;
  }

  .focus-card {
    flex-direction: column;
    align-items: stretch;
  }

  .focus-thumb {
    width: 100%;
    height: 160px;
  }
}
</style>
