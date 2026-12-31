import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

export function createWheelPrizeLayout() {
  const grid = new w2grid({
    name: 'wheelPrizeGrid',
    header: '<i class="fa fa-gift"></i> Wheel Prizes',
    url: {
      get: '/api/v1/wheel/prize/grid',
      remove: '/api/v1/wheel/prize/remove',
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
        field: 'slot',
        text: 'Sector',
        size: '60px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'layer',
        text: 'Layer',
        size: '60px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'xp',
        text: 'XP',
        size: '60px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'coins',
        text: 'Coins',
        size: '60px',
        render: 'int',
        sortable: true,
      },
      {
        field: 'item',
        text: 'Prize Item',
        size: '220px',
        render: 'dropdown',
        sortable: true,
      },
    ],
    sortData: [
      { field: 'layer', direction: 'asc' },
      { field: 'slot', direction: 'asc' },
    ],
    onAdd: function(event) { openWheelPrizePopup(event) },
    onEdit: function(event) { openWheelPrizePopup(event) },
    onDblClick: function(event) { openWheelPrizePopup(event) },
  })

  const helpLayout = new w2layout({
    name: 'wheelPrizeHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/wheel_prizes.html')
    },
  })

  const layout = new w2layout({
    name: 'wheelPrizeLayout',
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

function openWheelPrizePopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'wheelPrizeForm',
    url: '/api/v1/wheel/prize/form',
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
          group: 'Wheel Prize',
        },
      },
      {
        field: 'slot',
        type: 'int',
        required: true,
        options: { min: 1, max: 10 },
        html: {
          label: 'Sector',
          attr: 'size="10"',
          text: ' 1 - 10',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'layer',
        type: 'int',
        required: true,
        options: { min: 1, max: 3 },
        html: {
          label: 'Layer',
          attr: 'size="10"',
          text: ' 1 - 3',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'xp',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'XP',
          attr: 'size="10" placeholder="0"',
          span: 6,
          column: 0,
          group: 'Rewards',
        },
      },
      {
        field: 'coins',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'Coins',
          attr: 'size="10" placeholder="0"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'item',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/item/dropdown'),
        html: {
          label: 'Prize Item',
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
    title: isEditMode ? 'Edit Wheel Prize' : 'New Wheel Prize',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 480, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

