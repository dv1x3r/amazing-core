import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import { createContainerAssetGrid } from './containers.js'

export function createNPCLayout() {
  const grid = new w2grid({
    name: 'npcGrid',
    header: '<i class="fa fa-user-tie"></i> NPCs',
    url: {
      get: '/api/v1/npc/grid',
      remove: '/api/v1/npc/remove',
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
      toolbarSearch: true,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
        searchable: 'int',
      },
      {
        field: 'container',
        text: 'Asset Container',
        size: '220px',
        render: 'dropdown',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'name',
        text: 'NPC Name',
        size: '200px',
        render: 'text',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'zone',
        text: 'Zone',
        size: '220px',
        render: 'dropdown',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'is_locked',
        text: 'Locked',
        size: '70px',
        render: 'toggle',
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'name', direction: 'asc' },
    ],
    onAdd: function(event) { openNPCPopup(event) },
    onEdit: function(event) { openNPCPopup(event) },
    onDblClick: function(event) { openNPCPopup(event) },
    onSearch: function(event) { helpers.searchAllFilter(event) },
    onSelect: function(event) { reloadDetails(event) },
    onDelete: async function(event) {
      await event.complete
      loadContainerAssets(0)
      loadStoreItems(0)
    },
  })

  const storeGrid = new w2grid({
    name: 'npcStoreGrid',
    header: '<i class="fa fa-store"></i> Store Items',
    url: {
      get: '/api/v1/npc/:id/store/grid',
      remove: '/api/v1/npc/store/remove',
    },
    routeData: { id: 0 },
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
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'item',
        text: 'Store Item',
        size: '100%',
        render: 'dropdown',
      },
    ],
    onAdd: function(event) { openNPCStoreItemPopup(event) },
    onEdit: function(event) { openNPCStoreItemPopup(event) },
    onDblClick: function(event) { openNPCStoreItemPopup(event) },
  })

  async function loadStoreItems(npcID) {
    storeGrid.routeData.id = npcID
    if (npcID == 0) {
      storeGrid.clear()
      storeGrid.toolbar.disable('w2ui-add')
    } else {
      await storeGrid.reload()
      storeGrid.toolbar.enable('w2ui-add')
    }
  }

  const { containerAssetGrid, loadContainerAssets } = createContainerAssetGrid()

  async function reloadDetails(event) {
    await event.complete
    const tabs = layout.get('main').tabs
    if (tabs.active == 'help') {
      tabs.click('container')
    }
    const selection = event.owner.getSelection()
    const npc = selection.length == 1 ? event.owner.get(selection[0]) : null
    loadContainerAssets(npc?.container.id ?? 0, npc?.container_name)
    loadStoreItems(npc?.id ?? 0)
  }

  const helpLayout = new w2layout({
    name: 'npcHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/npcs.html')
    },
  })

  const layout = new w2layout({
    name: 'npcLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: grid },
      {
        type: 'main',
        tabs: {
          tabs: [
            { id: 'container', text: 'Asset Container', component: containerAssetGrid },
            { id: 'store', text: 'Store Items', component: storeGrid },
            { id: 'help', text: 'Information', component: helpLayout },
          ],
          onClick: event => tabManager.OnClick(event),
        },
      },
    ],
    onRender: async function(event) {
      loadContainerAssets(0)
      loadStoreItems(0)
      await event.complete
      event.owner.get('main').tabs.click('container')
    },
    onDestroy: function() {
      grid.destroy()
      containerAssetGrid.destroy()
      storeGrid.destroy()
      helpLayout.destroy()
    },
  })

  const tabManager = new helpers.TabManager(layout.get('main').tabs)

  return layout
}

function openNPCPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'npcForm',
    url: '/api/v1/npc/form',
    record: record,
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
        field: 'oid_type',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/oidtype/dropdown'),
        html: {
          label: 'Container OID',
          attr: 'size="15" placeholder="OID Type"',
          text: ' @oid',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'oid',
        type: 'text',
        html: {
          label: '',
          attr: 'size="20" placeholder="Automatic"',
          anchor: '@oid',
        },
      },
      {
        field: 'container_name',
        type: 'text',
        required: true,
        html: {
          label: 'Container Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'name',
        type: 'text',
        required: true,
        html: {
          label: 'NPC Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'zone',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/zone/dropdown'),
        html: {
          label: 'Zone',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'is_locked',
        type: 'checkbox',
        html: {
          label: 'Is Locked',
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
    title: isEditMode ? 'Edit NPC' : 'New NPC',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 380, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function openNPCStoreItemPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'npcStoreItemForm',
    url: '/api/v1/npc/:id/store/form',
    routeData: { id: event.owner.routeData.id },
    record: record,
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
        field: 'item',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/item/dropdown'),
        html: {
          label: 'Store Item',
          attr: 'style="width:100%;" placeholder="Type to search..."',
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
    title: isEditMode ? 'Edit Store Item' : 'New Store Item',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 220, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

