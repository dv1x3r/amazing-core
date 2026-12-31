import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

export function createRandomNameLayout() {
  const grid = new w2grid({
    name: 'randomNameGrid',
    header: '<i class="fa fa-dice"></i> Random Names',
    url: {
      get: '/api/v1/randname/grid',
      remove: '/api/v1/randname/remove',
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
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
        searchable: 'int',
      },
      {
        field: 'part_type',
        text: 'Part Type',
        size: '120px',
        render: 'text',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'name',
        text: 'Name',
        size: '200px',
        render: 'text',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'part_type', direction: 'asc' },
      { field: 'name', direction: 'asc' },
    ],
    onAdd: function(event) { openRandomNamePopup(event) },
    onEdit: function(event) { openRandomNamePopup(event) },
    onDblClick: function(event) { openRandomNamePopup(event) },
    onSearch: function(event) { helpers.searchAllFilter(event) },
  })

  const helpLayout = new w2layout({
    name: 'randomNameHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/random_names.html')
    },
  })

  const layout = new w2layout({
    name: 'randomNameLayout',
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

function openRandomNamePopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'randomNameForm',
    url: '/api/v1/randname/form',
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
        field: 'part_type',
        type: 'text',
        required: true,
        html: {
          label: 'Part Type',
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
          label: 'Name',
          attr: 'style="width:100%;"',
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
    title: isEditMode ? 'Edit Random Name' : 'New Random Name',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 260, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

