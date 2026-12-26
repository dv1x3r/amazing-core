import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

export function createFishLayout() {
  const grid = new w2grid({
    name: 'fishGrid',
    header: '<i class="fa fa-fish"></i> Fishing',
    url: {
      get: '/api/v1/fish/grid',
      remove: '/api/v1/fish/remove',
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
    },
    columns: [
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
      },
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'item',
        text: 'Fish',
        size: '200px',
        render: 'dropdown',
        sortable: true,
      },
      {
        field: 'rarity',
        text: 'Rarity',
        size: '100px',
        render: 'text',
        sortable: true,
      },
      {
        field: 'river',
        text: 'River Chance',
        size: '100px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'ocean',
        text: 'Ocean Chance',
        size: '100px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'pond',
        text: 'Pond Chance',
        size: '100px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'swamp',
        text: 'Swamp Chance',
        size: '100px',
        render: 'int',
        sortable: true,
      },
    ],
    sortData: [
      { field: 'item', direction: 'asc' },
    ],
    onAdd: function(event) { openFishPopup(event) },
    onEdit: function(event) { openFishPopup(event) },
    onDblClick: function(event) { openFishPopup(event) },
  })

  return new w2layout({
    name: 'fishLayout',
    panels: [
      { type: 'left', html: grid, resizable: true, size: -420 },
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/fishing.html')
    },
    onDestroy: function() {
      grid.destroy()
    },
  })
}

function openFishPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'fishForm',
    url: '/api/v1/fish/form',
    record: record ?? { rarity: 'Common' },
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
          label: 'Fish',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'rarity',
        type: 'select',
        required: true,
        options: { items: ['Common', 'Rare', 'Legendary', 'Mythical'] },
        html: {
          label: 'Rarity',
          attr: 'style="width:120px;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'river',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'River Chance',
          attr: 'size="10" placeholder="0"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'ocean',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'Ocean Chance',
          attr: 'size="10" placeholder="0"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'pond',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'Pond Chance',
          attr: 'size="10" placeholder="0"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'swamp',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'Swamp Chance',
          attr: 'size="10" placeholder="0"',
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
    title: isEditMode ? 'Edit Fish' : 'New Fish',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 420, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

