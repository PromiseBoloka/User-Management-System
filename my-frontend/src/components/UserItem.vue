<template>
  <li>
    {{ user.Username }} ({{ user.Email }} - {{ user.FirstName }} {{ user.LastName }})
    <button @click="deleteUser">Delete</button>
  </li>
</template>

<script>
import api from "../services/api";

export default {
  props: ["user"],
  methods: {
    async deleteUser() {
      await api.deleteUser(this.user.ID);
      this.$emit("userDeleted");
    },
  },
};
</script>
