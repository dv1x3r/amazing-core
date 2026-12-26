import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

export function createBuildingLayout() {
  const grid = new w2grid({
    name: 'buildingGrid',
    header: '<i class="fa fa-building"></i> Buildings',
    url: {
      get: '/api/v1/building/grid',
      remove: '/api/v1/building/remove',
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
        field: 'default_stage',
        text: 'Default Stage',
        size: '100px',
        render: 'int',
        sortable: true,
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'container', direction: 'asc' },
    ],
    onAdd: function(event) { openBuildingPopup(event) },
    onEdit: function(event) { openBuildingPopup(event) },
    onDblClick: function(event) { openBuildingPopup(event) },
  })

  return new w2layout({
    name: 'buildingLayout',
    panels: [
      { type: 'left', html: grid, resizable: true, size: -420 },
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/buildings.html')
    },
    onDestroy: function() {
      grid.destroy()
    },
  })
}

function openBuildingPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'buildingForm',
    url: '/api/v1/building/form',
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
        field: 'default_stage',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'Default Stage',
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
    title: isEditMode ? 'Edit Building' : 'New Building',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

