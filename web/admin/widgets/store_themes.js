import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import { createContainerAssetGrid } from './containers.js'

export function createStoreThemeLayout() {
  const grid = new w2grid({
    name: 'storeThemeGrid',
    header: '<i class="fa fa-store"></i> Store Themes',
    url: {
      get: '/api/v1/store/theme/grid',
      remove: '/api/v1/store/theme/remove',
    },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'container',
        text: 'Asset Container',
        size: '220px',
        render: 'dropdown-tooltip',
      },
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'ordinal',
        text: 'Ordinal',
        size: '70px',
        render: 'int',
      },
      {
        field: 'items',
        text: 'Items',
        size: '70px',
        render: 'int',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
    ],
    onAdd: function(event) { openStoreThemePopup(event) },
    onEdit: function(event) { openStoreThemePopup(event) },
    onDblClick: function(event) { openStoreThemePopup(event) },
    onLoad: async function(event) {
      const grid = event.owner
      const data = event.detail.data
      if (data?.status != 'success') return
      const themes = data.records
      themes.forEach(x => {
        x.recid = x.id
        x.w2ui = { children: themes.filter(y => y.parent.id == x.id) }
      })
      data.records = themes.filter(x => x.parent.id == null)
      data.total = data.records.length
      await event.complete
      // expand adds the children to grid.records, so the loop reaches them too
      for (const record of grid.records) {
        grid.expand(record.recid, true)
      }
      grid.refresh()
    },
    onCollapse: function(event) { event.preventDefault() },
    onSelect: function(event) { reloadContainer(event) },
    onDelete: async function(event) {
      await event.complete
      loadContainerAssets(0)
    },
  })

  const { containerAssetGrid, loadContainerAssets } = createContainerAssetGrid()

  async function reloadContainer(event) {
    await event.complete
    layout.get('main').tabs.click('container')
    const selection = event.owner.getSelection()
    const record = selection.length == 1 ? event.owner.get(selection[0]) : null
    await loadContainerAssets(record?.container.id ?? 0, record?.container.text)
  }

  const helpLayout = new w2layout({
    name: 'storeThemeHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/store_themes.html')
    },
  })

  const layout = new w2layout({
    name: 'storeThemeLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: grid },
      {
        type: 'main',
        tabs: {
          tabs: [
            { id: 'container', text: 'Asset Container', component: containerAssetGrid },
            { id: 'help', text: 'Information', component: helpLayout },
          ],
          onClick: event => tabManager.OnClick(event),
        },
      },
    ],
    onRender: async function(event) {
      loadContainerAssets(0)
      await event.complete
      event.owner.get('main').tabs.click('container')
    },
    onDestroy: function() {
      grid.destroy()
      containerAssetGrid.destroy()
      helpLayout.destroy()
    },
  })

  const tabManager = new helpers.TabManager(layout.get('main').tabs)

  return layout
}

function openStoreThemePopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'storeThemeForm',
    url: '/api/v1/store/theme/form',
    record: record ?? { ordinal: 1 },
    fields: [
      {
        field: 'id',
        type: 'text',
        html: {
          label: 'ID',
          attr: 'size="15" readonly',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'container',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/container/dropdown'),
        html: {
          label: 'Asset Container',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'parent',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/store/theme/dropdown'),
        html: {
          label: 'Parent Theme',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'ordinal',
        type: 'int',
        required: true,
        html: {
          label: 'Ordinal',
          attr: 'size="10"',
          span: 6,
          column: 0,
        },
      },
    ],
    actions: {
      async Save() {
        const res = await this.save()
        if (res.status == 'success') {
          event.owner.reload()
          w2popup.close()
        }
      },
      Cancel() { w2popup.close() },
    },
  })
  w2popup.open({
    title: isEditMode ? 'Edit Store Theme' : 'New Store Theme',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

