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
      },
      {
        field: 'item',
        text: 'Fish Item',
        size: '220px',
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
        text: '% River',
        size: '80px',
        render: 'percent:0',
        style: 'text-align: center;',
        sortable: true,
      },
      {
        field: 'ocean',
        text: '% Ocean',
        size: '80px',
        render: 'percent:0',
        style: 'text-align: center;',
        sortable: true,
      },
      {
        field: 'pond',
        text: '% Pond',
        size: '80px',
        render: 'percent:0',
        style: 'text-align: center;',
        sortable: true,
      },
      {
        field: 'swamp',
        text: '% Swamp',
        size: '80px',
        render: 'percent:0',
        style: 'text-align: center;',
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

  const helpLayout = new w2layout({
    name: 'fishHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/fishing.html')
    },
  })

  const layout = new w2layout({
    name: 'fishLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: grid },
      {
        type: 'main',
        tabs: {
          tabs: [
            { id: 'help', text: 'Information', component: helpLayout },
          ],
          onClick: event => tabManager.OnClick(event),
        },
      },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.get('main').tabs.click('help')
    },
    onDestroy: function() {
      grid.destroy()
      helpLayout.destroy()
    },
  })

  const tabManager = new helpers.TabManager(layout.get('main').tabs)

  return layout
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
          group: 'Fish',
        },
      },
      {
        field: 'item',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/item/dropdown'),
        html: {
          label: 'Fish Item',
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
        type: 'percent',
        options: { min: 0, max: 100, precision: 0 },
        html: {
          label: '% River',
          attr: 'size="10" placeholder="0%"',
          span: 6,
          column: 0,
          group: 'Chance',
        },
      },
      {
        field: 'ocean',
        type: 'percent',
        options: { min: 0, max: 100, precision: 0 },
        html: {
          label: '% Ocean',
          attr: 'size="10" placeholder="0%"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'pond',
        type: 'percent',
        options: { min: 0, max: 100, precision: 0 },
        html: {
          label: '% Pond',
          attr: 'size="10" placeholder="0%"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'swamp',
        type: 'percent',
        options: { min: 0, max: 100, precision: 0 },
        html: {
          label: '% Swamp',
          attr: 'size="10" placeholder="0%"',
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
    width: 600, height: 520, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

