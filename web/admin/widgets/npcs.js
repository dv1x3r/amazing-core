import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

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
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
        searchable: 'int',
      },
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'name',
        text: 'NPC Name',
        size: '200px',
        render: 'text',
        sortable: true,
        searchable: 'text',
      },
      {
        field: 'container',
        text: 'Asset Container',
        size: '300px',
        render: 'dropdown-tooltip',
        sortable: true,
        searchable: 'text',
      },
      {
        field: 'zone',
        text: 'Zone',
        size: '300px',
        render: 'dropdown-tooltip',
        sortable: true,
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
    onSelect: function(event) { reloadStoreGrid(event) },
    onDelete: async function(event) {
      await event.complete
      clearStoreGrid()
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
        text: 'Item',
        size: '100%',
        render: 'dropdown',
      },
    ],
    onAdd: function(event) { openNPCStoreItemPopup(event) },
    onEdit: function(event) { openNPCStoreItemPopup(event) },
    onDblClick: function(event) { openNPCStoreItemPopup(event) },
  })

  function clearStoreGrid() {
    storeGrid.routeData.id = 0
    storeGrid.clear()
    storeGrid.toolbar.disable('w2ui-add')
  }

  async function reloadStoreGrid(event) {
    await event.complete
    const selection = event.owner.getSelection()
    if (selection.length != 1) {
      clearStoreGrid()
    } else {
      storeGrid.routeData.id = selection[0]
      await storeGrid.reload()
      storeGrid.toolbar.enable('w2ui-add')
    }
  }

  return new w2layout({
    name: 'npcLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: grid },
      { type: 'main', html: storeGrid },
      { type: 'right', size: '25%', resizable: true },
    ],
    onRender: async function(event) {
      clearStoreGrid()
      await event.complete
      event.owner.load('right', '/admin/pages/npcs.html')
    },
    onDestroy: function() {
      grid.destroy()
      storeGrid.destroy()
    },
  })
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
    width: 600, height: 320, showMax: false, resizable: false,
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
          label: 'Item',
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

