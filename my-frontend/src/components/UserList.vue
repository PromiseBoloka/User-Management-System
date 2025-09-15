<template>
  <div>
    <UserForm @userCreated="fetchUsers" />
    <h2>Users</h2>
    <ul v-if="users.length">
      <li v-for="user in users" :key="user.ID">
        {{ user.firstName }} {{ user.lastName }} ({{ user.username }})
        <button @click="deleteUser(user.ID)">Delete</button>
      </li>
    </ul>
    <p v-else>No users found.</p>
  </div>
</template>

<script>
import UserForm from "./UserForm.vue";
import api from "../services/api";

export default {
  components: { UserForm },
  data() {
    return {
      users: [],
    };
  },
  created() {
    this.fetchUsers();
  },
  methods: {
    async fetchUsers() {
      try {
        const res = await api.getUsers();
        this.users = res.data;
      } catch (err) {
        console.error("Error fetching users:", err);
      }
    },
    async deleteUser(id) {
      if (!confirm("Are you sure you want to delete this user?")) return;
      try {
        await api.deleteUser(id);
        this.fetchUsers(); // Refresh the list after deletion
      } catch (err) {
        console.error("Error deleting user:", err);
      }
    },
  },
};
</script>

<style scoped>
ul {
  list-style-type: none;
  padding: 0;
}

li {
  background-color: #fefefe;
  margin-bottom: 10px;
  padding: 10px 15px;
  border-radius: 5px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

button {
  padding: 5px 10px;
  border: none;
  background-color: #c0392b;
  color: #fff;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s ease;
}

button:hover {
  background-color: #e74c3c;
}
</style>
