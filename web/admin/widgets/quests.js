import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import { createContainerAssetGrid } from './containers.js'

export function createQuestLayout() {
  const npcListGrid = new w2grid({
    name: 'questNPCListGrid',
    header: '<i class="fa fa-user-tie"></i> NPCs',
    url: {
      get: '/api/v1/npc/grid',
    },
    recid: 'id',
    recordHeight: 28,
    multiSelect: false,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: false,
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
        field: 'name',
        text: 'NPC Name',
        size: '100%',
        render: 'text',
        sortable: true,
      },
      {
        field: 'quests',
        text: '# Quests',
        size: '70px',
        render: 'int',
        sortable: true,
      },
    ],
    sortData: [
      { field: 'name', direction: 'asc' },
    ],
    onSelect: function(event) { reloadQuestGrid(event) },
    onDelete: function(event) { event.preventDefault() },
  })

  const questGrid = new w2grid({
    name: 'questGrid',
    header: '<i class="fa fa-scroll"></i> Quests',
    url: {
      get: '/api/v1/npc/:id/quest/grid',
      remove: '/api/v1/npc/quest/remove',
    },
    routeData: { id: 0 },
    recid: 'id',
    recordHeight: 26,
    reorderRows: true,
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
        field: 'container',
        text: 'Asset Container',
        size: '220px',
        render: 'dropdown',
      },
      {
        field: 'activity',
        text: 'Activity',
        size: '160px',
        render: 'text',
      },
      {
        field: 'yard_npc',
        text: 'Yard NPC',
        size: '220px',
        render: 'dropdown',
      },
      {
        field: 'repeatable',
        text: 'Repeatable',
        size: '80px',
        render: 'toggle',
      },
      {
        field: 'xp',
        text: 'XP',
        size: '60px',
        render: 'int',
      },
      {
        field: 'coins',
        text: 'Coins',
        size: '60px',
        render: 'int',
      },
      {
        field: 'npc_points',
        text: 'NPC Points',
        size: '80px',
        render: 'int',
      },
      {
        field: 'item',
        text: 'Reward Item',
        size: '220px',
        render: 'dropdown',
      },
    ],
    onAdd: function(event) { openQuestPopup(event) },
    onEdit: function(event) { openQuestPopup(event) },
    onDblClick: function(event) { openQuestPopup(event) },
    onReorderRow: function(event) { helpers.w2reorder(event, { url: '/api/v1/npc/quest/reorder' }) },
    onSelect: function(event) { reloadStepGrid(event) },
    onReload: function() { clearStepGrid() },
    onLoad: function(event) { reloadContainer(event) },
  })

  const stepGrid = new w2grid({
    name: 'questStepGrid',
    header: '<i class="fa fa-shoe-prints"></i> Steps',
    url: {
      get: '/api/v1/quest/:id/step/grid',
      remove: '/api/v1/npc/quest/remove',
    },
    routeData: { id: 0 },
    recid: 'id',
    recordHeight: 26,
    reorderRows: true,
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
        field: 'container',
        text: 'Asset Container',
        size: '100%',
        render: 'dropdown',
      },
    ],
    onAdd: function(event) { openQuestStepPopup(event) },
    onEdit: function(event) { openQuestStepPopup(event) },
    onDblClick: function(event) { openQuestStepPopup(event) },
    onReorderRow: function(event) { helpers.w2reorder(event, { url: '/api/v1/npc/quest/reorder' }) },
    onSelect: function(event) { reloadStepRuleGrid(event) },
    onReload: function() { reloadRuleGrid(stepGrid.routeData.id) },
    onLoad: function(event) { reloadContainer(event) },
  })

  const ruleGrid = new w2grid({
    name: 'questRuleGrid',
    header: '<i class="fa fa-list-check"></i> Rules',
    url: {
      get: '/api/v1/quest/:id/rule/grid',
      remove: '/api/v1/quest/rule/remove',
    },
    routeData: { id: 0 },
    recid: 'id',
    recordHeight: 26,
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
        field: 'item',
        text: 'Quest Item',
        size: '100%',
        render: 'dropdown',
      },
      {
        field: 'amount',
        text: 'Amount',
        size: '70px',
        render: 'int',
      },
    ],
    onAdd: function(event) { openQuestRulePopup(event) },
    onEdit: function(event) { openQuestRulePopup(event) },
    onDblClick: function(event) { openQuestRulePopup(event) },
  })

  const subLayout = new w2layout({
    name: 'questSubLayout',
    padding: 5,
    panels: [
      { type: 'top', size: '33%', resizable: true, html: questGrid },
      { type: 'main', html: stepGrid },
      { type: 'bottom', size: '33%', resizable: true, html: ruleGrid },
    ],
    onDestroy: function() {
      questGrid.destroy()
      stepGrid.destroy()
      ruleGrid.destroy()
    },
  })

  const { containerAssetGrid, loadContainerAssets } = createContainerAssetGrid()

  function clearQuestGrid() {
    questGrid.routeData.id = 0
    questGrid.clear()
    questGrid.toolbar.disable('w2ui-add')
    clearStepGrid()
  }

  function clearStepGrid() {
    stepGrid.routeData.id = 0
    stepGrid.clear()
    stepGrid.toolbar.disable('w2ui-add')
    reloadRuleGrid(0)
  }

  // the assets of the same step or quest as the rules
  async function reloadContainer(event) {
    await event?.complete
    const questID = ruleGrid.routeData.id
    const quest = stepGrid.get(questID) ?? questGrid.get(questID)
    const containerID = quest?.container.id ?? 0
    if (containerID != containerAssetGrid.routeData.id) {
      await loadContainerAssets(containerID, quest?.container_name)
    }
  }

  // the rules of the selected step, or of the selected quest when no step is selected
  async function reloadRuleGrid(questID) {
    ruleGrid.routeData.id = questID
    ruleGrid.clear()
    ruleGrid.toolbar.disable('w2ui-add')
    reloadContainer()
    if (questID != 0) {
      await ruleGrid.reload()
      // a quest with steps has no rules of its own
      if (questID != stepGrid.routeData.id || stepGrid.records.length == 0) {
        ruleGrid.toolbar.enable('w2ui-add')
      }
    }
  }

  async function reloadStepGrid(event) {
    await event.complete
    layout.get('right').tabs.click('container')
    const selection = event.owner.getSelection()
    if (selection.length != 1) {
      clearStepGrid()
    } else {
      stepGrid.routeData.id = selection[0]
      await stepGrid.reload()
      stepGrid.toolbar.enable('w2ui-add')
      await reloadRuleGrid(selection[0])
    }
  }

  async function reloadStepRuleGrid(event) {
    await event.complete
    layout.get('right').tabs.click('container')
    const selection = event.owner.getSelection()
    await reloadRuleGrid(selection.length == 1 ? selection[0] : stepGrid.routeData.id)
  }

  async function reloadQuestGrid(event) {
    await event.complete
    const selection = event.owner.getSelection()
    if (selection.length != 1) {
      clearQuestGrid()
    } else {
      questGrid.routeData.id = selection[0]
      clearStepGrid()
      await questGrid.reload()
      questGrid.toolbar.enable('w2ui-add')
    }
  }

  const helpLayout = new w2layout({
    name: 'questHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/quests.html')
    },
  })

  const layout = new w2layout({
    name: 'questLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '270px', resizable: true, html: npcListGrid },
      { type: 'main', html: subLayout },
      {
        type: 'right',
        size: '40%',
        resizable: true,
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
      clearQuestGrid()
      loadContainerAssets(0)
      await event.complete
      event.owner.get('right').tabs.click('container')
    },
    onDestroy: function() {
      npcListGrid.destroy()
      subLayout.destroy()
      containerAssetGrid.destroy()
      helpLayout.destroy()
    },
  })

  const tabManager = new helpers.TabManager(layout.get('right').tabs)

  return layout
}

function openQuestPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'questForm',
    url: '/api/v1/npc/:id/quest/form',
    routeData: { id: event.owner.routeData.id },
    record: record ?? { repeatable: true },
    fields: [
      {
        field: 'id',
        type: 'text',
        html: {
          label: 'ID',
          attr: 'size="15" readonly',
          span: 6,
          column: 0,
          group: 'Quest',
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
        field: 'activity',
        type: 'text',
        html: {
          label: 'Activity',
          attr: 'style="width:100%;" placeholder="Activity.Fishing.River"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'yard_npc',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/npc/dropdown'),
        html: {
          label: 'Yard NPC',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'repeatable',
        type: 'checkbox',
        html: {
          label: 'Repeatable',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'xp',
        type: 'int',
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
        html: {
          label: 'Coins',
          attr: 'size="10" placeholder="0"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'npc_points',
        type: 'int',
        html: {
          label: 'NPC Points',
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
          label: 'Reward Item',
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
    title: isEditMode ? 'Edit Quest' : 'New Quest',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 620, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function openQuestStepPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'questStepForm',
    url: '/api/v1/quest/:id/step/form',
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
    title: isEditMode ? 'Edit Step' : 'New Step',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 260, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

function openQuestRulePopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'questRuleForm',
    url: '/api/v1/quest/:id/rule/form',
    routeData: { id: event.owner.routeData.id },
    record: record ?? { amount: 1 },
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
        options: helpers.remoteListOptions('/api/v1/container/dropdown'),
        html: {
          label: 'Quest Item',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'amount',
        type: 'int',
        required: true,
        html: {
          label: 'Amount',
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
    title: isEditMode ? 'Edit Rule' : 'New Rule',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 260, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

