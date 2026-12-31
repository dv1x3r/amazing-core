import { w2layout, w2sidebar, w2toolbar } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

helpers.w2init()
helpers.w2initLocale()

export const dashboardSidebar = new w2sidebar({
  name: 'dashboardSidebar',
  flatButton: true,
  topHTML: `
    <div id="sidebar-top" style="margin: 3px 5px;">
      <div style="margin: 10px 5px;">
        <div style="margin-bottom: 10px; font-size: 16px;">
          Amazing Core Dashboard
        </div>
        <div style="display: flex; justify-content: space-between; font-size: 12px;">
          <span id="sidebar-host">Loading...</span>
          <span id="sidebar-version"></span>
        </div>
      </div>
      <div>
        <input id="dashboard-sidebar-search" class="w2ui-input" style="width:100%;" placeholder="Jump to...">
      </div>
    </div>
  `,
  bottomHTML: '<div id="logout-toolbar" style="height: 40px;"></div>',
  nodes: [
    {
      id: 'welcome',
      text: 'Welcome',
      icon: 'fa fa-house',
      selected: true,
      onClick: function() {
        tabManager.OpenTab({
          id: 'welcome',
          name: 'Welcome',
          closable: false,
          createWidget: createWelcomeLayout,
        })
      },
    },
    {
      id: 'assets-group',
      text: 'Assets',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'assets',
          text: 'Assets',
          icon: 'fa-brands fa-unity',
          onClick: async function() {
            const module = await import('./widgets/assets.js')
            tabManager.OpenTab({
              id: 'assets',
              name: 'Assets',
              createWidget: module.createAssetGrid,
            })
          },
        },
        {
          id: 'asset-files',
          text: 'Asset Files',
          icon: 'fa fa-file',
          onClick: async function() {
            const module = await import('./widgets/blob_db.js')
            tabManager.OpenTab({
              id: 'asset-files',
              name: 'Asset Files',
              createWidget: module.createBlobLayout,
            })
          },
        },
        {
          id: 'asset-containers',
          text: 'Asset Containers',
          icon: 'fa fa-folder-open',
          onClick: async function() {
            const module = await import('./widgets/containers.js')
            tabManager.OpenTab({
              id: 'asset-containers',
              name: 'Asset Containers',
              createWidget: module.createContainerLayout,
            })
          },
        },
      ],
    },
    {
      id: 'site-frame-group',
      text: 'Site Frame',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'site-frame',
          text: 'Site Frame',
          icon: 'fa fa-layer-group',
          onClick: async function() {
            const module = await import('./widgets/site_frame.js')
            tabManager.OpenTab({
              id: 'site-frame',
              name: 'Site Frame',
              createWidget: module.createSiteFrameLayout,
            })
          },
        },
      ],
    },
    {
      id: 'world-group',
      text: 'World',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'zones',
          text: 'Zones',
          icon: 'fa fa-location-dot',
          onClick: async function() {
            const module = await import('./widgets/zones.js')
            tabManager.OpenTab({
              id: 'zones',
              name: 'Zones',
              createWidget: module.createZoneLayout,
            })
          },
        },
        {
          id: 'buildings',
          text: 'Buildings',
          icon: 'fa fa-building',
          onClick: async function() {
            const module = await import('./widgets/buildings.js')
            tabManager.OpenTab({
              id: 'buildings',
              name: 'Buildings',
              createWidget: module.createBuildingLayout,
            })
          },
        },
        {
          id: 'npcs',
          text: 'NPCs',
          icon: 'fa fa-user-tie',
          onClick: async function() {
            const module = await import('./widgets/npcs.js')
            tabManager.OpenTab({
              id: 'npcs',
              name: 'NPCs',
              createWidget: module.createNPCLayout,
            })
          },
        },
        {
          id: 'quests',
          text: 'Quests',
          icon: 'fa fa-scroll',
          onClick: async function() {
            const module = await import('./widgets/quests.js')
            tabManager.OpenTab({
              id: 'quests',
              name: 'Quests',
              createWidget: module.createQuestLayout,
            })
          },
        },
      ],
    },
    {
      id: 'activities-group',
      text: 'Activities',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'wheel-prizes',
          text: 'Wheel Prizes',
          icon: 'fa fa-gift',
          onClick: async function() {
            const module = await import('./widgets/wheel_prizes.js')
            tabManager.OpenTab({
              id: 'wheel-prizes',
              name: 'Wheel Prizes',
              createWidget: module.createWheelPrizeLayout,
            })
          },
        },
        {
          id: 'fishing',
          text: 'Fishing',
          icon: 'fa fa-fish',
          onClick: async function() {
            const module = await import('./widgets/fishing.js')
            tabManager.OpenTab({
              id: 'fishing',
              name: 'Fishing',
              createWidget: module.createFishLayout,
            })
          },
        },
      ],
    },
    {
      id: 'items-group',
      text: 'Items',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'items',
          text: 'Items',
          icon: 'fa fa-football',
          onClick: async function() {
            const module = await import('./widgets/items.js')
            tabManager.OpenTab({
              id: 'items',
              name: 'Items',
              createWidget: module.createItemLayout,
            })
          },
        },
        {
          id: 'item-categories',
          text: 'Item Categories',
          icon: 'fa fa-tags',
          onClick: async function() {
            const module = await import('./widgets/item_categories.js')
            tabManager.OpenTab({
              id: 'item-categories',
              name: 'Item Categories',
              createWidget: module.createItemCategoryLayout,
            })
          },
        },
        {
          id: 'store-themes',
          text: 'Store Themes',
          icon: 'fa fa-store',
          onClick: async function() {
            const module = await import('./widgets/store_themes.js')
            tabManager.OpenTab({
              id: 'store-themes',
              name: 'Store Themes',
              createWidget: module.createStoreThemeLayout,
            })
          },
        },
      ],
    },
    {
      id: 'players-group',
      text: 'Players',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'players',
          text: 'Players',
          icon: 'fa fa-users',
          onClick: async function() {
            const module = await import('./widgets/players.js')
            tabManager.OpenTab({
              id: 'players',
              name: 'Players',
              createWidget: module.createPlayerLayout,
            })
          },
        },
        {
          id: 'avatars',
          text: 'Avatars',
          icon: 'fa fa-user-astronaut',
          onClick: async function() {
            const module = await import('./widgets/avatars.js')
            tabManager.OpenTab({
              id: 'avatars',
              name: 'Avatars',
              createWidget: module.createAvatarLayout,
            })
          },
        },
        {
          id: 'random-names',
          text: 'Random Names',
          icon: 'fa fa-dice',
          onClick: async function() {
            const module = await import('./widgets/random_names.js')
            tabManager.OpenTab({
              id: 'random-names',
              name: 'Random Names',
              createWidget: module.createRandomNameLayout,
            })
          },
        },
      ],
    },
    {
      id: 'tools-group',
      text: 'Tools',
      group: true,
      expanded: true,
      groupShowHide: false,
      onCollapse(event) {
        event.preventDefault()
      },
      nodes: [
        {
          id: 'log-watcher',
          text: 'Log Watcher',
          icon: 'fa fa-terminal',
          onClick: async function() {
            const module = await import('./widgets/log_watcher.js')
            tabManager.OpenTab({
              id: 'log-watcher',
              name: 'Log Watcher',
              createWidget: module.createLogWatcherGrid,
            })
          },
        },
        {
          id: 'sql-explorer',
          text: 'SQL Explorer',
          icon: 'fa fa-database',
          expanded: false,
          hidden: true,
          onClick: async function() {
            const module = await import('/lib/w2ui.widgets.js')
            tabManager.OpenTab({
              id: 'sql-explorer',
              name: 'SQL Explorer',
              createWidget: () => module.createSqlExplorerLayout({ url: '/api/v1/sql' }),
            })
          },
          nodes: await (async () => {
            const res = await fetch('/queries/')
            const text = await res.text()
            const filenames = [...text.matchAll(/href="([^"]+)"/g)].map(m => m[1]).sort()
            return filenames.map(filename => ({
              id: `query-${filename}`,
              text: filename,
              icon: 'fa fa-file-code',
              onClick: async function() {
                const res = await fetch(`/queries/${filename}`)
                const initialQuery = await res.text()
                const module = await import('/lib/w2ui.widgets.js')
                tabManager.OpenTab({
                  id: `query-${filename}`,
                  name: filename,
                  createWidget: () => module.createSqlExplorerLayout({ url: '/api/v1/sql', initialQuery }),
                })
              },
            }))
          })(),
        },
      ],
    },
  ],
  onRender: async function(event) {
    await event.complete
    document.getElementById('sidebar-host').innerText = '@' + window.location.host
    document.getElementById('sidebar-version').innerText = document.getElementById('app-config').dataset.version
    if (document.getElementById('app-config').dataset.explorer == 'true') {
      event.owner.show('sql-explorer')
    }
    new w2toolbar({
      name: 'logoutToolbar',
      box: '#logout-toolbar',
      items: [
        {
          type: 'button',
          id: 'logout',
          text: 'Log out',
          icon: 'fa fa-right-from-bracket',
          onClick: async () => {
            await fetch('/logout', { method: 'POST' })
            window.location = '/'
          },
        },
        {
          type: 'button',
          id: 'website',
          icon: 'fa fa-globe',
          tooltip: 'Website',
          onClick: () => window.open('https://amazingcore.org', '_blank'),
        },
        {
          type: 'button',
          id: 'github',
          icon: 'fa-brands fa-github',
          tooltip: 'GitHub',
          onClick: () => window.open('https://github.com/dv1x3r/amazing-core', '_blank'),
        },
        {
          type: 'button',
          id: 'discord',
          icon: 'fa-brands fa-discord',
          tooltip: 'Discord',
          onClick: () => window.open('https://discord.gg/TWfTBbfdA9', '_blank'),
        },
        { type: 'spacer' },
        {
          type: 'button',
          id: 'donate',
          icon: 'fa fa-heart',
          tooltip: 'Donate',
          onClick: () => window.open('https://ko-fi.com/dv1x3r', '_blank'),
        },
        {
          id: 'dark',
          type: 'check',
          icon: 'fa fa-moon',
          tooltip: 'Dark Theme',
          checked: helpers.isDarkTheme(),
          onClick: async function(event) {
            await event.complete
            helpers.setDarkTheme(event.detail.item.checked)
          },
        },
      ],
    })
    const search = helpers.registerSidebarSearch(dashboardSidebar)
    const el = document.getElementById('dashboard-sidebar-search')
    el.addEventListener('keyup', e => search(e.target.value))
  },
  onFlat: async function(event) {
    await event.complete
    const search = document.getElementById('dashboard-sidebar-search')
    search.value = ''
    search.dispatchEvent(new Event('keyup'))
    dashboardLayout.set('left', { size: event.owner.flat ? 50 : 250 })
    // w2ui clears the selection
    event.owner.select(dashboardLayout.get('main').tabs.active)
  },
})

const dashboardLayout = new w2layout({
  name: 'dashboardLayout',
  box: '#dashboard-layout',
  panels: [
    { type: 'left', size: 250, html: dashboardSidebar },
    {
      type: 'main',
      style: 'border-left: 1px solid #e0e0e0;',
      tabs: {
        reorder: true,
        onClick: event => {
          tabManager.OnClick(event)
          dashboardSidebar.unselect()
          dashboardSidebar.select(event.target)
        },
        onClose: event => tabManager.OnClose(event),
      },
    },
  ],
})

export const tabManager = new helpers.TabManager(dashboardLayout.get('main').tabs)

dashboardSidebar.click('welcome')

function createWelcomeLayout() {
  return new w2layout({
    name: 'welcomeLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/welcome.html')
    },
  })
}

