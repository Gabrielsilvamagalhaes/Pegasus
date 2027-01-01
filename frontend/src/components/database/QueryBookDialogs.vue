<script setup lang="ts">
import { inject } from 'vue'
import { useSavedQueries } from '../../composables/database/useSavedQueries'
import { databaseServiceKey } from '../../services/database/databaseService'
import { queryBookServiceKey } from '../../services/database/queryBookService'
import QueryQuestionDialog from './QueryQuestionDialog.vue'
import SaveQueryDialog from './SaveQueryDialog.vue'

/** What saved queries and the history ask the user. Two parts of the window open these. */

// Optional: a window built without the services has no databases to ask about.
const service = inject(databaseServiceKey, null)
const book = inject(queryBookServiceKey, null)
const saved = service && book && useSavedQueries(book, service)
</script>

<template>
  <template v-if="service && book && saved">
    <SaveQueryDialog :saved="saved" />
    <QueryQuestionDialog :saved="saved" :service="service" :book="book" />
  </template>
</template>
