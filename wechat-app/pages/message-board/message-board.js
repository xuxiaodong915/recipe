// pages/message-board/message-board.js
const api = require('../../utils/api')
const util = require('../../utils/util')
const app = getApp()

Page({
  data: {
    loading: true,
    messages: [],
    page: 1,
    size: 20,
    hasMore: true,
    sending: false,
    inputContent: '',
    canSend: false,
    recipeFilter: null,
    currentUserId: ''
  },

  onLoad(options) {
    const recipeId = options.recipe_id
    const recipeName = options.recipe_name ? decodeURIComponent(options.recipe_name) : ''

    if (recipeId && recipeName) {
      this.setData({
        recipeFilter: { id: parseInt(recipeId), name: recipeName }
      })
      wx.setNavigationBarTitle({ title: `讨论：${recipeName}` })
    }

    this.setData({
      currentUserId: util.getUserId()
    })

    this.loadMessages(true)
  },

  async loadMessages(reset = false) {
    const { page, size } = this.data
    const currentPage = reset ? 1 : page

    if (reset) {
      this.setData({ loading: true, page: 1 })
    }

    try {
      let recipeId = null
      if (this.data.recipeFilter) {
        recipeId = this.data.recipeFilter.id
      }

      const res = await api.getMessages(currentPage, size, recipeId)

      let newMessages
      if (reset) {
        newMessages = res.messages || []
      } else {
        // Append new messages, avoid duplicates by ID
        const existingIds = new Set(this.data.messages.map(m => m.id))
        const fresh = (res.messages || []).filter(m => !existingIds.has(m.id))
        newMessages = [...this.data.messages, ...fresh]
      }

      this.setData({
        loading: false,
        messages: newMessages,
        page: currentPage,
        hasMore: newMessages.length < res.total
      })
    } catch (err) {
      this.setData({ loading: false })
      console.warn('Failed to load messages:', err)
    }
  },

  loadMore() {
    if (this.data.hasMore && !this.data.loading) {
      this.setData({ page: this.data.page + 1 }, () => {
        this.loadMessages(false)
      })
    }
  },

  async onPullDownRefresh() {
    await this.loadMessages(true)
    wx.stopPullDownRefresh()
  },

  onInputChange(e) {
    const value = e.detail.value
    this.setData({
      inputContent: value,
      canSend: value.trim().length > 0
    })
  },

  async submitMessage() {
    const content = this.data.inputContent.trim()
    if (!content || this.data.sending) return

    this.setData({ sending: true })

    try {
      const userId = util.getUserId()
      // Use a simple display name derived from userId
      const userName = '食客' + userId.slice(-4)

      let recipeId = null
      if (this.data.recipeFilter) {
        recipeId = this.data.recipeFilter.id
      }

      const res = await api.createMessage(userId, userName, content, recipeId)

      // Prepend new message to list
      const newMessage = res.message
      this.setData({
        messages: [newMessage, ...this.data.messages],
        inputContent: '',
        canSend: false,
        sending: false
      })
    } catch (err) {
      this.setData({ sending: false })
      util.showToast(err.msg || '发送失败')
    }
  },

  async deleteMessage(e) {
    const id = e.currentTarget.dataset.id
    const userId = util.getUserId()

    wx.showModal({
      title: '删除留言',
      content: '确定要删除这条留言吗？',
      success: async (modalRes) => {
        if (modalRes.confirm) {
          try {
            await api.deleteMessage(id, userId)
            const messages = this.data.messages.filter(m => m.id !== id)
            this.setData({ messages })
            util.showToast('已删除', 'success')
          } catch (err) {
            util.showToast(err.msg || '删除失败')
          }
        }
      }
    })
  },

  clearFilter() {
    this.setData({
      recipeFilter: null
    })
    wx.setNavigationBarTitle({ title: '留言板' })
    this.loadMessages(true)
  },

  goToRecipe(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({
      url: `/pages/recipe-detail/recipe-detail?id=${id}`
    })
  }
})
